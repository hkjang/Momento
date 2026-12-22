package service

import (
	"hash/fnv"
	"slices"

	"github.com/hkjang/Momento/internal/model"
)

// CollectionFeatures names the parts of automatic collection that can be switched
// off from the console, and the events each of them produces. The page view and
// the session are not among them: without those the rest cannot be read, and
// stopping them is what stopping collection is for.
var CollectionFeatures = map[string][]string{
	"clicks":      {"click", "outbound_click", "file_download"},
	"scroll":      {"scroll"},
	"forms":       {"form_start", "form_submit"},
	"engagement":  {"user_engagement"},
	"errors":      {"error", "resource_error"},
	"vitals":      {"web_vital"},
	"frustration": {"rage_click", "dead_click", "rapid_back", "form_retry", "repeated_search", "error_after_click", "slow_interaction"},
	"search":      {"search", "search_click", "search_refine"},
}

// muteSeconds is how long a tracker that has been told to be quiet stays quiet
// before it asks again. It asks by sending what it has next, so this is also how
// long a site takes to come back after collection is resumed.
const muteSeconds = 600

// CollectionControl is one site's setting. The zero value is not the default:
// use DefaultCollectionControl.
type CollectionControl struct {
	Enabled          bool     `json:"collection_enabled"`
	SampleRate       int      `json:"sample_rate"`
	DisabledFeatures []string `json:"disabled_features"`
}

func DefaultCollectionControl() CollectionControl {
	return CollectionControl{Enabled: true, SampleRate: 100, DisabledFeatures: []string{}}
}

// TrackerControl is what the answer to a delivery tells the tracker. It is left
// out when there is nothing to say, and a tracker that is told nothing goes back
// to what its snippet asks for.
type TrackerControl struct {
	// Mute is how many seconds this visitor's tracker should send nothing.
	Mute int `json:"mute,omitempty"`
	// Off lists the events not to send.
	Off []string `json:"off,omitempty"`
}

// Receipt is the collector's answer to a delivery it did not refuse.
type Receipt struct {
	ID       int64
	Accepted int
	// Reason says why nothing was kept, when nothing was.
	Reason  string
	Control *TrackerControl
}

// sampled decides by visitor, so that a person is either measured from beginning
// to end or not at all. The decision depends on nothing but the identifier and
// the rate: raising the rate keeps everybody who was already in.
func (c CollectionControl) sampled(visitorID string) bool {
	if c.SampleRate >= 100 {
		return true
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(visitorID))
	// FNV leaves its low bits poorly mixed for identifiers that differ only at
	// the end, which numbered ones do.
	v := h.Sum32()
	v ^= v >> 16
	v *= 0x85ebca6b
	v ^= v >> 13
	v *= 0xc2b2ae35
	v ^= v >> 16
	return int(v%100) < c.SampleRate
}

func (c CollectionControl) disabledEvents() []string {
	off := []string{}
	for _, feature := range c.DisabledFeatures {
		off = append(off, CollectionFeatures[feature]...)
	}
	slices.Sort(off)
	return off
}

// apply enforces the setting on a delivery. The tracker is told as well, but it
// may be an older one that does not listen, or a page that has been open since
// before the change, so what the tracker does is an economy and this is the rule.
// It returns a receipt when nothing is left to store.
func (c CollectionControl) apply(req *model.CollectRequest, fromBrowser bool) (*TrackerControl, *Receipt) {
	if !c.Enabled || !c.sampled(req.VisitorID) {
		reason := "COLLECTION_STOPPED"
		if c.Enabled {
			reason = "SAMPLED_OUT"
		}
		return nil, &Receipt{Reason: reason, Control: &TrackerControl{Mute: muteSeconds}}
	}
	// The features are the browser tracker's. A server that sends an event called
	// "search" chose to.
	off := c.disabledEvents()
	if len(off) == 0 || !fromBrowser {
		return nil, nil
	}
	control := &TrackerControl{Off: off}
	req.Events = slices.DeleteFunc(req.Events, func(event model.IncomingEvent) bool {
		return slices.Contains(off, event.Name)
	})
	if len(req.Events) == 0 {
		return control, &Receipt{Reason: "FEATURE_DISABLED", Control: control}
	}
	return control, nil
}
