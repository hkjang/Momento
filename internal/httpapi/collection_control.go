package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/hkjang/Momento/internal/auth"
	"github.com/hkjang/Momento/internal/service"
	"github.com/jackc/pgx/v5"
)

func (s *Server) getCollectionControl(w http.ResponseWriter, r *http.Request) {
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	control := service.DefaultCollectionControl()
	var updated *time.Time
	err = s.DB.QueryRow(r.Context(), `SELECT collection_enabled,sample_rate,disabled_features,updated_at FROM site_collection_controls WHERE site_id=$1`, siteID).
		Scan(&control.Enabled, &control.SampleRate, &control.DisabledFeatures, &updated)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		writeQueryError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"control": control, "updated_at": updated})
}

// putCollectionControl replaces the setting. Stopping collection or measuring a
// share of the visitors moves every figure of the site, so the change is written
// on the change calendar as well: whoever reads the drop later is not the person
// who made it.
func (s *Server) putCollectionControl(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.FromContext(r.Context())
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	// Pointers, because a request that forgot a field must not stop a site.
	var in struct {
		Enabled          *bool     `json:"collection_enabled"`
		SampleRate       *int      `json:"sample_rate"`
		DisabledFeatures *[]string `json:"disabled_features"`
	}
	if err := decodeJSON(r, &in, 64<<10); err != nil {
		writeError(w, 400, "INVALID_PAYLOAD", err.Error())
		return
	}
	if in.Enabled == nil || in.SampleRate == nil || in.DisabledFeatures == nil {
		writeError(w, 400, "INVALID_COLLECTION_CONTROL", "collection_enabled, sample_rate and disabled_features are all required")
		return
	}
	if *in.SampleRate < 1 || *in.SampleRate > 100 {
		writeError(w, 400, "INVALID_COLLECTION_CONTROL", "sample_rate must be between 1 and 100")
		return
	}
	features := slices.Clone(*in.DisabledFeatures)
	slices.Sort(features)
	features = slices.Compact(features)
	for _, feature := range features {
		if _, ok := service.CollectionFeatures[feature]; !ok {
			writeError(w, 400, "INVALID_COLLECTION_CONTROL", fmt.Sprintf("unknown feature %q", feature))
			return
		}
	}
	next := service.CollectionControl{Enabled: *in.Enabled, SampleRate: *in.SampleRate, DisabledFeatures: append([]string{}, features...)}

	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		writeError(w, 500, "COLLECTION_CONTROL_SAVE_FAILED", err.Error())
		return
	}
	defer tx.Rollback(r.Context())
	// The site's row is the lock: a site that was never changed has no control
	// row, and two first changes would both read the default.
	previous := service.DefaultCollectionControl()
	_, err = tx.Exec(r.Context(), `SELECT 1 FROM sites WHERE id=$1 FOR NO KEY UPDATE`, siteID)
	if err == nil {
		err = tx.QueryRow(r.Context(), `SELECT collection_enabled,sample_rate,disabled_features FROM site_collection_controls WHERE site_id=$1`, siteID).
			Scan(&previous.Enabled, &previous.SampleRate, &previous.DisabledFeatures)
		if errors.Is(err, pgx.ErrNoRows) {
			err = nil
		}
	}
	title := describeControlChange(previous, next)
	if err == nil && title != "" {
		_, err = tx.Exec(r.Context(), `INSERT INTO site_collection_controls(site_id,collection_enabled,sample_rate,disabled_features,updated_by) VALUES($1,$2,$3,$4,$5)
			ON CONFLICT(site_id) DO UPDATE SET collection_enabled=excluded.collection_enabled,sample_rate=excluded.sample_rate,disabled_features=excluded.disabled_features,updated_by=excluded.updated_by,updated_at=now()`,
			siteID, next.Enabled, next.SampleRate, next.DisabledFeatures, p.ID)
		if err == nil {
			metadata, _ := json.Marshal(map[string]any{"previous": previous, "current": next})
			_, err = tx.Exec(r.Context(), `INSERT INTO analytics_annotations(site_id,workspace_id,environment,occurred_at,kind,title,description,source,metadata,created_by)
				SELECT s.id,s.workspace_id,e.name,now(),'manual',$2,'콘솔에서 수집 설정을 바꿨습니다. 이 시점 전후의 수치는 수집 범위가 다릅니다.','collection_control',$3,$4
				FROM sites s JOIN site_environments e ON e.site_id=s.id AND e.active WHERE s.id=$1`, siteID, title, metadata, p.ID)
		}
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		writeError(w, 500, "COLLECTION_CONTROL_SAVE_FAILED", err.Error())
		return
	}
	if title != "" {
		s.audit(r.Context(), &p, "collection_control.update", "site", siteID.String(), map[string]any{"previous": previous, "current": next}, s.clientIP(r))
	}
	writeJSON(w, 200, map[string]any{"control": next, "changed": title != ""})
}

// featureLabels are the names the console uses, for the change calendar.
var featureLabels = map[string]string{
	"clicks": "클릭", "scroll": "스크롤", "forms": "양식", "engagement": "참여 시간",
	"errors": "오류", "vitals": "성능 지표", "frustration": "불편 신호", "search": "검색",
}

// describeControlChange says what changed, or nothing when nothing did.
func describeControlChange(previous, next service.CollectionControl) string {
	parts := []string{}
	if previous.Enabled != next.Enabled {
		if next.Enabled {
			parts = append(parts, "수집 재개")
		} else {
			parts = append(parts, "수집 중지")
		}
	}
	if previous.SampleRate != next.SampleRate {
		parts = append(parts, fmt.Sprintf("샘플링 %d%% → %d%%", previous.SampleRate, next.SampleRate))
	}
	names := func(in, notIn []string) string {
		out := []string{}
		for _, feature := range in {
			if !slices.Contains(notIn, feature) {
				out = append(out, featureLabels[feature])
			}
		}
		return strings.Join(out, "·")
	}
	if off := names(next.DisabledFeatures, previous.DisabledFeatures); off != "" {
		parts = append(parts, off+" 수집 끔")
	}
	if on := names(previous.DisabledFeatures, next.DisabledFeatures); on != "" {
		parts = append(parts, on+" 수집 켬")
	}
	return strings.Join(parts, ", ")
}
