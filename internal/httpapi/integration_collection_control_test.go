package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func (f fixture) collectFrom(t *testing.T, visitor, origin string, names ...string) map[string]any {
	t.Helper()
	events := []string{}
	for _, name := range names {
		events = append(events, fmt.Sprintf(`{"id":%q,"name":%q,"timestamp":%d}`, uuid.NewString(), name, time.Now().UnixMilli()))
	}
	key := ""
	if origin == "" {
		key = f.serverKey
	}
	body := fmt.Sprintf(`{"site_id":%q,"tracking_key":%q,"environment":"prd","visitor_id":%q,"session_id":"s","events":[%s]}`, f.siteKey, key, visitor, strings.Join(events, ","))
	request := httptest.NewRequest(http.MethodPost, "/collect/v1/events", strings.NewReader(body))
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	recorder := httptest.NewRecorder()
	f.server.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("collector answered %d: %s", recorder.Code, recorder.Body)
	}
	var out map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (f fixture) control(t *testing.T, body string) {
	t.Helper()
	f.do(t, http.MethodPut, "/api/v1/sites/"+f.siteKey+"/collection-control", body)
}

// What the console sets has to hold for a tracker that has never heard of it, so
// it is checked on what is stored and not on what the tracker is told.
func TestCollectionIsControlledFromTheConsole(t *testing.T) {
	pool := testPool(t)
	f := seed(t, pool)
	const origin = "https://portal.internal"
	queued := func() int {
		var n int
		if err := pool.QueryRow(t.Context(), `SELECT coalesce(sum(jsonb_array_length(payload->'request'->'events')),0) FROM event_inbox WHERE site_id=$1`, f.siteID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	expect := func(what string, answer map[string]any, accepted float64, reason any) {
		t.Helper()
		if answer["accepted"] != accepted || answer["reason"] != reason {
			t.Fatalf("%s: %v", what, answer)
		}
	}
	start := queued()

	answer := f.collectFrom(t, "v1", origin, "page_view", "scroll")
	expect("as shipped", answer, 2, nil)
	if _, told := answer["control"]; told {
		t.Fatalf("a site nobody changed answers with a control: %v", answer)
	}
	if queued() != start+2 {
		t.Fatalf("queued %d events, not 2", queued()-start)
	}

	f.control(t, `{"collection_enabled":true,"sample_rate":100,"disabled_features":["scroll","vitals"]}`)
	answer = f.collectFrom(t, "v1", origin, "page_view", "scroll", "web_vital")
	expect("features off", answer, 1, nil)
	if off := fmt.Sprint(answer["control"].(map[string]any)["off"]); off != "[scroll web_vital]" {
		t.Fatalf("the tracker is told %s", off)
	}
	expect("nothing left", f.collectFrom(t, "v1", origin, "scroll"), 0, "FEATURE_DISABLED")
	expect("a server's own event of that name", f.collectFrom(t, "v1", "", "scroll"), 1, nil)
	if queued() != start+4 {
		t.Fatalf("queued %d events, not 4", queued()-start)
	}

	f.control(t, `{"collection_enabled":false,"sample_rate":100,"disabled_features":[]}`)
	for _, from := range []string{origin, ""} {
		answer = f.collectFrom(t, "v1", from, "page_view", "purchase")
		expect("stopped", answer, 0, "COLLECTION_STOPPED")
		if answer["control"].(map[string]any)["mute"].(float64) <= 0 {
			t.Fatalf("the tracker is not told to stop: %v", answer)
		}
	}
	if queued() != start+4 {
		t.Fatal("a stopped site stored events")
	}

	// A share of the visitors: the same ones every time, and none of them halved.
	f.control(t, `{"collection_enabled":true,"sample_rate":25,"disabled_features":[]}`)
	kept := map[string]bool{}
	for i := range 400 {
		visitor := fmt.Sprintf("visitor-%d", i)
		kept[visitor] = f.collectFrom(t, visitor, origin, "page_view")["accepted"] == float64(1)
	}
	n := 0
	for visitor, in := range kept {
		if in {
			n++
		}
		if again := f.collectFrom(t, visitor, "", "purchase")["accepted"] == float64(1); again != in {
			t.Fatalf("%s is measured in the browser (%t) and not by the server (%t)", visitor, in, again)
		}
	}
	if n < 65 || n > 135 {
		t.Fatalf("25%% of 400 visitors came to %d", n)
	}
	// A higher rate adds visitors and drops none.
	f.control(t, `{"collection_enabled":true,"sample_rate":60,"disabled_features":[]}`)
	for visitor, in := range kept {
		if in && f.collectFrom(t, visitor, origin, "page_view")["accepted"] != float64(1) {
			t.Fatalf("%s was measured at 25%% and not at 60%%", visitor)
		}
	}

	f.control(t, `{"collection_enabled":true,"sample_rate":100,"disabled_features":[]}`)
	if answer = f.collectFrom(t, "v1", origin, "page_view"); answer["control"] != nil || answer["accepted"] != float64(1) {
		t.Fatalf("after everything was put back: %v", answer)
	}

	// Whoever reads the drop later finds out why.
	var titles string
	if err := pool.QueryRow(t.Context(), `SELECT string_agg(title,' / ' ORDER BY occurred_at) FROM analytics_annotations WHERE site_id=$1 AND source='collection_control' AND environment='prd'`, f.siteID).Scan(&titles); err != nil {
		t.Fatal(err)
	}
	if want := "스크롤·성능 지표 수집 끔 / 수집 중지, 스크롤·성능 지표 수집 켬 / 수집 재개, 샘플링 100% → 25% / 샘플링 25% → 60% / 샘플링 60% → 100%"; titles != want {
		t.Fatalf("the change calendar says %q", titles)
	}
	// Saving what is already set is not a change.
	f.control(t, `{"collection_enabled":true,"sample_rate":100,"disabled_features":[]}`)
	var entries, audits int
	if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM analytics_annotations WHERE site_id=$1 AND source='collection_control' AND environment='prd'),(SELECT count(*) FROM audit_logs WHERE action='collection_control.update' AND resource_id=$1::text)`, f.siteID).Scan(&entries, &audits); err != nil {
		t.Fatal(err)
	}
	if entries != 5 || audits != 5 {
		t.Fatalf("5 changes left %d calendar entries and %d audit entries", entries, audits)
	}
}

// A request that leaves a field out must not be read as one that stops the site.
func TestCollectionControlRefusesWhatItCannotMean(t *testing.T) {
	pool := testPool(t)
	f := seed(t, pool)
	for _, body := range []string{
		`{}`,
		`{"sample_rate":50,"disabled_features":[]}`,
		`{"collection_enabled":true,"disabled_features":[]}`,
		`{"collection_enabled":true,"sample_rate":0,"disabled_features":[]}`,
		`{"collection_enabled":true,"sample_rate":101,"disabled_features":[]}`,
		`{"collection_enabled":true,"sample_rate":100,"disabled_features":["page_view"]}`,
	} {
		request := httptest.NewRequest(http.MethodPut, "/api/v1/sites/"+f.siteKey+"/collection-control", strings.NewReader(body))
		request.AddCookie(&http.Cookie{Name: "momento_session", Value: f.sessionCook})
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		f.server.Handler().ServeHTTP(recorder, request)
		if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), "INVALID_COLLECTION_CONTROL") {
			t.Errorf("%s was answered %d: %s", body, recorder.Code, recorder.Body)
		}
	}
	if got := f.do(t, http.MethodGet, "/api/v1/sites/"+f.siteKey+"/collection-control", ""); got["control"].(map[string]any)["collection_enabled"] != true {
		t.Fatalf("a refused request changed the setting: %v", got)
	}
}
