package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// collectorConfigTTL is how long another instance's change can go unnoticed. A
// change made through this process is seen at once: the console's writes call
// Forget.
const collectorConfigTTL = 15 * time.Second

// collectorConfigLimit bounds the memory a site's environments can take.
const collectorConfigLimit = 10_000

type contractDefinition struct {
	mode   string
	schema []byte
}

type eventContracts struct {
	current  int
	versions map[int]contractDefinition
}

// collectRules is what decides whether an event fits its contract. It is shared
// between requests and never written to once it has been read.
type collectRules struct {
	mode   string
	events map[string]eventContracts
}

type remembered struct {
	value   any
	expires time.Time
}

// CollectorConfig keeps the site, its environment and its event contracts between
// requests. They change when an administrator changes them and were read three
// times for every delivery of every page. Only answers are kept: a site that is
// not there yet, or a database that is not, is asked for again.
type CollectorConfig struct {
	mu      sync.RWMutex
	entries map[string]remembered
	// generation says whether Forget was called while an entry was being read,
	// because what was read then may be what was just replaced.
	generation uint64
}

func NewCollectorConfig() *CollectorConfig {
	return &CollectorConfig{entries: map[string]remembered{}}
}

// Forget drops everything, so that a key that was rotated, a policy that was
// tightened or a site that was deleted counts from the next event on.
func (c *CollectorConfig) Forget() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.generation++
	c.entries = map[string]remembered{}
	c.mu.Unlock()
}

func recall[T any](c *CollectorConfig, key string, load func() (T, error)) (T, error) {
	if c == nil {
		return load()
	}
	c.mu.RLock()
	entry, ok := c.entries[key]
	generation := c.generation
	c.mu.RUnlock()
	if ok && time.Now().Before(entry.expires) {
		return entry.value.(T), nil
	}
	value, err := load()
	if err != nil {
		return value, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.generation == generation {
		if len(c.entries) >= collectorConfigLimit {
			c.entries = map[string]remembered{}
		}
		c.entries[key] = remembered{value: value, expires: time.Now().Add(collectorConfigTTL)}
	}
	return value, nil
}

func (s CollectorService) site(ctx context.Context, siteKey string) (SiteForCollect, error) {
	return recall(s.Config, "site|"+siteKey, func() (SiteForCollect, error) {
		var site SiteForCollect
		err := s.DB.QueryRow(ctx, `SELECT id,site_key,tracking_key_hash,server_api_key_hash,allowed_domains,least(1000,greatest(1,coalesce((SELECT (value->>'max_events_per_request')::int FROM settings WHERE key='security'),100))),(SELECT value FROM settings WHERE key='privacy'),timezone,coalesce(c.collection_enabled,true),coalesce(c.sample_rate,100),coalesce(c.disabled_features,'{}') FROM sites LEFT JOIN site_collection_controls c ON c.site_id=sites.id WHERE site_key=$1 AND active`, siteKey).
			Scan(&site.ID, &site.SiteKey, &site.TrackingHash, &site.ServerKeyHash, &site.AllowedDomains, &site.MaxEvents, &site.PrivacyRaw, &site.Timezone, &site.Control.Enabled, &site.Control.SampleRate, &site.Control.DisabledFeatures)
		if errors.Is(err, pgx.ErrNoRows) {
			return site, errors.New("unknown site")
		}
		if err != nil {
			return site, unavailable(err)
		}
		return site, nil
	})
}

func (s CollectorService) contracts(ctx context.Context, siteID uuid.UUID, environment string) (collectRules, error) {
	return recall(s.Config, "rules|"+siteID.String()+"|"+environment, func() (collectRules, error) {
		rules := collectRules{events: map[string]eventContracts{}}
		err := s.DB.QueryRow(ctx, `SELECT contract_mode FROM site_environments WHERE site_id=$1 AND name=$2 AND active`, siteID, environment).Scan(&rules.mode)
		if errors.Is(err, pgx.ErrNoRows) {
			return rules, ErrUnknownEnvironment
		}
		if err != nil {
			return rules, unavailable(err)
		}
		rows, err := s.DB.Query(ctx, `SELECT d.name,d.current_version,v.version,v.validation_mode,v.schema
			FROM event_definitions d JOIN event_contract_versions v ON v.site_id=d.site_id AND v.event_name=d.name
			WHERE d.site_id=$1 AND v.status<>'draft'`, siteID)
		if err != nil {
			return rules, unavailable(err)
		}
		defer rows.Close()
		for rows.Next() {
			var name string
			var current, version int
			var item contractDefinition
			if err := rows.Scan(&name, &current, &version, &item.mode, &item.schema); err != nil {
				return rules, unavailable(err)
			}
			contracts, ok := rules.events[name]
			if !ok {
				contracts = eventContracts{current: current, versions: map[int]contractDefinition{}}
			}
			contracts.versions[version] = item
			rules.events[name] = contracts
		}
		if err := rows.Err(); err != nil {
			return rules, unavailable(err)
		}
		return rules, nil
	})
}
