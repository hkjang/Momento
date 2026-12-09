package httpapi

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hkjang/Momento/internal/auth"
	"github.com/hkjang/Momento/internal/insight"
	"github.com/jackc/pgx/v5"
)

func (s *Server) siteTimezone(ctx context.Context, siteID uuid.UUID) (string, *time.Location, error) {
	var name string
	if err := s.DB.QueryRow(ctx, `SELECT timezone FROM sites WHERE id=$1`, siteID).Scan(&name); err != nil {
		return "", nil, err
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return "", nil, fmt.Errorf("invalid site timezone %q", name)
	}
	return name, location, nil
}

func (s *Server) dateRange(r *http.Request, siteID uuid.UUID) (time.Time, time.Time, error) {
	_, location, err := s.siteTimezone(r.Context(), siteID)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	now := time.Now().In(location)
	to := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location).AddDate(0, 0, 1)
	from := to.AddDate(0, 0, -30)
	parse := func(v string) (time.Time, error) {
		if len(v) == 10 {
			return time.ParseInLocation("2006-01-02", v, location)
		}
		return time.Parse(time.RFC3339, v)
	}
	if v := r.URL.Query().Get("from"); v != "" {
		from, err = parse(v)
		if err != nil {
			return from, to, err
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		to, err = parse(v)
		if err != nil {
			return from, to, err
		}
		if len(v) == 10 {
			to = to.AddDate(0, 0, 1)
		}
	}
	if !from.Before(to) {
		return from, to, fmt.Errorf("date range must be positive")
	}
	// The site's query policy caps how far back an interactive read may go. It was
	// enforced only by the query builder, so an administrator who lowered the limit
	// to protect the database still had every report screen reading without one —
	// and those are the heavy ones.
	if err := s.enforceRangePolicy(r.Context(), siteID, from, to); err != nil {
		return from, to, err
	}
	return from.UTC(), to.UTC(), nil
}

// rangeExceedsPolicy is returned when a request asks for more days than the
// site's query policy allows. It is a distinct type so the handler can answer
// with its own code instead of folding it into a malformed-range error.
type rangeExceedsPolicy struct {
	Days    int
	Allowed int
}

func (e rangeExceedsPolicy) Error() string {
	return fmt.Sprintf("조회 기간 %d일은 이 사이트의 최대 정확 조회 기간 %d일을 넘습니다. 기간을 줄이거나 관리자에게 정책 조정을 요청하세요.", e.Days, e.Allowed)
}

// writeRangeError answers a bad range. A range the site's policy forbids is a
// different problem from a malformed one — one is fixed by choosing a shorter
// period, the other by correcting the dates — so they do not share a code.
//
// The malformed case used to call this function again instead of answering. Every
// report endpoint routes a bad from/to through here, so one request with an
// unparseable date recursed until the stack ran out, and a Go stack overflow is
// fatal: it is not a panic the recoverer can catch, so the process died and took
// every other request with it.
func writeRangeError(w http.ResponseWriter, err error) {
	var policy rangeExceedsPolicy
	if errors.As(err, &policy) {
		writeError(w, 400, "RANGE_EXCEEDS_POLICY", err.Error())
		return
	}
	writeError(w, 400, "INVALID_RANGE", err.Error())
}

func (s *Server) enforceRangePolicy(ctx context.Context, siteID uuid.UUID, from, to time.Time) error {
	policy := s.loadQueryPolicy(ctx, siteID)
	if policy.MaxExactDays <= 0 {
		return nil
	}
	days := int(math.Ceil(to.Sub(from).Hours() / 24))
	if days > policy.MaxExactDays {
		return rangeExceedsPolicy{Days: days, Allowed: policy.MaxExactDays}
	}
	return nil
}

// explicitDateRange parses a caller-supplied range and applies the site's query
// policy. Enforcement is the default because the alternative was tried: the
// limit was added to the range helper the reports use and these callers kept
// their own, so the funnel and every MCP tool went on reading without one.
func (s *Server) explicitDateRange(ctx context.Context, siteID uuid.UUID, fromValue, toValue string) (time.Time, time.Time, error) {
	from, to, err := s.parseDateRange(ctx, siteID, fromValue, toValue)
	if err != nil {
		return from, to, err
	}
	if err := s.enforceRangePolicy(ctx, siteID, from, to); err != nil {
		return from, to, err
	}
	return from, to, nil
}

// parseDateRange is the same parsing without the policy. Only privacy deletion
// uses it: erasing a person's data has to be able to reach as far back as the
// data goes, and a reporting limit must not stand in the way of a compliance
// obligation.
func (s *Server) parseDateRange(ctx context.Context, siteID uuid.UUID, fromValue, toValue string) (time.Time, time.Time, error) {
	_, location, err := s.siteTimezone(ctx, siteID)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	from, err := time.ParseInLocation("2006-01-02", fromValue, location)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("from/to must use YYYY-MM-DD")
	}
	to, err := time.ParseInLocation("2006-01-02", toValue, location)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("from/to must use YYYY-MM-DD")
	}
	to = to.AddDate(0, 0, 1)
	if !from.Before(to) || to.Sub(from) > 3660*24*time.Hour {
		return time.Time{}, time.Time{}, fmt.Errorf("date range must be positive and at most 10 years")
	}
	return from.UTC(), to.UTC(), nil
}

// previousDateRange is the period a screen compares with. When the requested
// period runs to the end of today the comparison stops at the same point of the
// previous period, so a day in progress is not set against a finished one; see
// insight.ComparableRange.
func previousDateRange(from, to time.Time, location *time.Location) (time.Time, time.Time) {
	previousFrom, previousTo, _ := comparisonRange(from, to, location)
	return previousFrom, previousTo
}

// The point of comparison is taken to the minute. Two reads of the same report a
// moment apart are the same answer — the compression check reads a report twice
// and compares the documents, and a cache would too — and a second's precision
// says nothing a person comparing two periods can use.
func comparisonRange(from, to time.Time, location *time.Location) (time.Time, time.Time, bool) {
	return insight.ComparableRange(from, to, time.Now().Truncate(time.Minute), location)
}

func localDateBucketRange(from, to time.Time, location *time.Location) (time.Time, time.Time, bool) {
	localFrom, localTo := from.In(location), to.In(location)
	if localFrom.Hour() != 0 || localFrom.Minute() != 0 || localFrom.Second() != 0 || localFrom.Nanosecond() != 0 ||
		localTo.Hour() != 0 || localTo.Minute() != 0 || localTo.Second() != 0 || localTo.Nanosecond() != 0 {
		return time.Time{}, time.Time{}, false
	}
	return time.Date(localFrom.Year(), localFrom.Month(), localFrom.Day(), 0, 0, 0, 0, time.UTC),
		time.Date(localTo.Year(), localTo.Month(), localTo.Day(), 0, 0, 0, 0, time.UTC), true
}

func (s *Server) resolveSite(r *http.Request, param string) (uuid.UUID, error) {
	key := chi.URLParam(r, param)
	p, _ := auth.FromContext(r.Context())
	var id uuid.UUID
	err := s.DB.QueryRow(r.Context(), `SELECT s.id FROM sites s WHERE s.site_key=$1 AND s.active AND `+siteVisibleTo("s", "$2", "$3")+``, key, p.Role, p.ID).Scan(&id)
	return id, err
}

// resolveSiteByID resolves a site addressed by its uuid and applies the same
// workspace membership rule as resolveSite.
//
// The administrative routes on /api/v1/sites/{id} parsed the uuid straight from
// the path and never applied it. Their middleware checks that the caller is at
// least a workspace_admin; it does not check which workspace. Measured: a
// workspace_admin whose only membership was one workspace could rename, rotate
// the tracking key of, rotate the server key of, and delete a site in another —
// rotating a key stops that site collecting anything until someone redeploys its
// tracker, and the delete cannot be undone. Two handlers had the predicate
// inline and were right; four did not. Having one place to call is what stops
// that from being a per-handler decision.
//
// Unlike resolveSite this does not require the site to be active, because an
// inactive site still has to be manageable by the people who own it.
func (s *Server) resolveSiteByID(r *http.Request, param string) (uuid.UUID, bool, error) {
	id, err := uuid.Parse(chi.URLParam(r, param))
	if err != nil {
		return uuid.Nil, false, err
	}
	p, _ := auth.FromContext(r.Context())
	var out uuid.UUID
	err = s.DB.QueryRow(r.Context(), `SELECT s.id FROM sites s WHERE s.id=$1 AND `+siteVisibleTo("s", "$2", "$3")+``, id, p.Role, p.ID).Scan(&out)
	return out, true, err
}

func (s *Server) resolveSiteKey(ctx context.Context, key string) (uuid.UUID, error) {
	p, _ := auth.FromContext(ctx)
	var id uuid.UUID
	err := s.DB.QueryRow(ctx, `SELECT s.id FROM sites s WHERE s.site_key=$1 AND s.active AND `+siteVisibleTo("s", "$2", "$3")+``, key, p.Role, p.ID).Scan(&id)
	return id, err
}

// The period's figures moved to internal/insight so the scheduled digest reports
// the same numbers the overview screen shows. These names keep the call sites
// reading the way they did.
type metricSet = insight.MetricSet

func (s *Server) metrics(r *http.Request, siteID uuid.UUID, environment string, from, to time.Time) (metricSet, error) {
	return s.metricsContext(r.Context(), siteID, environment, from, to)
}

func (s *Server) metricsContext(ctx context.Context, siteID uuid.UUID, environment string, from, to time.Time) (metricSet, error) {
	return insight.New(s.DB).Metrics(ctx, siteID, environment, from, to)
}

func metricMap(m metricSet) map[string]any { return insight.MetricMap(m) }

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	from, to, err := s.dateRange(r, siteID)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	environment := requestEnvironment(r)
	timezone, location, err := s.siteTimezone(r.Context(), siteID)
	if err != nil {
		writeError(w, 500, "INVALID_TIMEZONE", err.Error())
		return
	}
	previousFrom, previousTo, partial := comparisonRange(from, to, location)
	// The period, the comparison period and the trend are independent reads. Run
	// one after another the landing screen waits for the sum of all three.
	var current, previous metricSet
	var trend []map[string]any
	granularity := trendGranularity(r.URL.Query().Get("granularity"), from, to, location)
	ctx, cancel := s.analyticalContext(r)
	defer cancel()
	err = insight.RunParallel(ctx, insight.QueryConcurrency,
		func(stepCtx context.Context) error {
			var stepErr error
			current, stepErr = s.metricsContext(stepCtx, siteID, environment, from, to)
			return stepErr
		},
		func(stepCtx context.Context) error {
			// A missing comparison period is not a failure: a new site has none.
			previous, _ = s.metricsContext(stepCtx, siteID, environment, previousFrom, previousTo)
			return nil
		},
		func(stepCtx context.Context) error {
			var stepErr error
			trend, stepErr = s.overviewTrend(stepCtx, siteID, environment, timezone, granularity, from, to, location)
			return stepErr
		})
	if err != nil {
		writeQueryError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"from": from, "to": to, "timezone": timezone, "environment": environment, "current": metricMap(current), "previous": metricMap(previous), "previous_from": previousFrom, "previous_to": previousTo, "comparison_partial": partial, "granularity": granularity, "trend": trend})
}

// hourlyTrendDays is the longest period the overview draws by the hour. Three
// or four days drawn by the day is three or four points — not a trend — while
// a week by the hour is 168, which a chart still reads comfortably.
const hourlyTrendDays = 7

// trendGranularity decides how the overview series is bucketed. The series has
// always been daily and API callers read it by date, so that stays the default;
// a caller asks for granularity=hour (or auto, which the console sends) and gets
// hours when the period is a week or shorter. The answer says which it got.
func trendGranularity(requested string, from, to time.Time, location *time.Location) string {
	if requested != "hour" && requested != "auto" {
		return "day"
	}
	if dateFrom, dateTo, daily := localDateBucketRange(from, to, location); daily && dateTo.Sub(dateFrom) <= hourlyTrendDays*24*time.Hour {
		return "hour"
	}
	return "day"
}

// overviewTrend reads the series the overview chart draws: by the hour for a
// short period, by the day otherwise — from the rollups when the range lines up
// with local dates and from the events when it does not.
//
// Every bucket of the period is present. A day or an hour with no events used
// to be missing from the answer, and the chart joined its neighbours across
// the gap, so a night with no traffic or an outage day read as a smooth line.
// It now reads as zero. Hours that have not happened yet are left out, so the
// line stops at now instead of falling to zero for the rest of today.
func (s *Server) overviewTrend(ctx context.Context, siteID uuid.UUID, environment, timezone, granularity string, from, to time.Time, location *time.Location) ([]map[string]any, error) {
	var rows pgx.Rows
	var err error
	dateFrom, dateTo, daily := localDateBucketRange(from, to, location)
	switch {
	case granularity == "hour":
		rows, err = s.DB.Query(ctx, `WITH buckets AS (
			SELECT generate_series($2::timestamptz AT TIME ZONE $4,
				least($3::timestamptz AT TIME ZONE $4, date_trunc('hour', now() AT TIME ZONE $4) + interval '1 hour') - interval '1 hour',
				interval '1 hour') bucket
		), counts AS (
			SELECT date_trunc('hour', event_timestamp AT TIME ZONE $4) bucket,count(DISTINCT entity_id) users,count(DISTINCT session_id) sessions,
				count(*) FILTER(WHERE event_name='page_view') page_views,count(*) events,count(*) FILTER(WHERE is_conversion) conversions
			FROM analytics_events WHERE site_id=$1 AND environment=$5 AND event_timestamp >= $2 AND event_timestamp < $3 GROUP BY 1
		)
		SELECT to_char(b.bucket,'YYYY-MM-DD"T"HH24:00'),coalesce(c.users,0),coalesce(c.sessions,0),coalesce(c.page_views,0),coalesce(c.events,0),coalesce(c.conversions,0)
		FROM buckets b LEFT JOIN counts c USING(bucket) ORDER BY b.bucket`, siteID, from, to, timezone, environment)
	case daily:
		rows, err = s.DB.Query(ctx, `WITH days AS (
			SELECT generate_series($2::date, $3::date - 1, interval '1 day')::date event_date
		), visitor_counts AS (
			SELECT d.event_date,count(DISTINCT coalesce('u:'||i.user_id,'v:'||d.visitor_id)) users
			FROM daily_site_visitors d LEFT JOIN visitor_identities i ON i.site_id=d.site_id AND i.visitor_id=d.visitor_id
			WHERE d.site_id=$1 AND d.environment=$4 AND d.event_date >= $2::date AND d.event_date < $3::date GROUP BY d.event_date
		), session_counts AS (
			SELECT event_date,count(DISTINCT session_id) sessions FROM daily_site_sessions
			WHERE site_id=$1 AND environment=$4 AND event_date >= $2::date AND event_date < $3::date GROUP BY event_date
		)
		SELECT to_char(days.event_date,'YYYY-MM-DD'),coalesce(v.users,0),coalesce(ss.sessions,0),coalesce(m.page_views,0),coalesce(m.events,0),coalesce(m.conversions,0)
		FROM days LEFT JOIN daily_site_metrics m ON m.site_id=$1 AND m.environment=$4 AND m.event_date=days.event_date
		LEFT JOIN visitor_counts v ON v.event_date=days.event_date LEFT JOIN session_counts ss ON ss.event_date=days.event_date
		ORDER BY days.event_date`, siteID, dateFrom, dateTo, environment)
	default:
		rows, err = s.DB.Query(ctx, `SELECT to_char(event_timestamp AT TIME ZONE $4,'YYYY-MM-DD') AS bucket,count(DISTINCT entity_id),count(DISTINCT session_id),count(*) FILTER(WHERE event_name='page_view'),count(*),count(*) FILTER(WHERE is_conversion) FROM analytics_events WHERE site_id=$1 AND environment=$5 AND event_timestamp >= $2 AND event_timestamp < $3 GROUP BY 1 ORDER BY 1`, siteID, from, to, timezone, environment)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	trend := []map[string]any{}
	for rows.Next() {
		var bucket string
		var users, sessions, views, events, conversions int64
		if err := rows.Scan(&bucket, &users, &sessions, &views, &events, &conversions); err != nil {
			return nil, err
		}
		trend = append(trend, map[string]any{"date": bucket, "users": users, "sessions": sessions, "page_views": views, "events": events, "conversions": conversions})
	}
	return trend, rows.Err()
}

// rowsToList collects a result set into the rows a screen draws.
//
// It used to drop a row whose scan failed and return what it had, and never look
// at rows.Err() — so a read that failed partway, or a column whose type stopped
// matching, produced a shorter list or an empty one, and the screen drew it as
// the answer. An empty list is what a site with no data looks like; a shorter one
// is not visibly anything at all.
//
// A scan failure is not one bad row, either. The scan is the same for every row,
// so a type that no longer matches fails all of them, and seventeen call sites
// would have answered "nothing to show" in unison.
func rowsToList(rows pgx.Rows, scan func() (map[string]any, error)) ([]map[string]any, error) {
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		v, err := scan()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Server) realtime(w http.ResponseWriter, r *http.Request) {
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	// Four reads of the same half hour, and the screen refreshes on a timer, so
	// running them one after another cost that wait on every tick.
	environment := requestEnvironment(r)
	ctx, cancel := s.analyticalContext(r)
	defer cancel()
	var u1, u5, u30, e30, p30 int64
	var topEvents, topPages, timeline []map[string]any
	if err := insight.RunParallel(ctx, insight.QueryConcurrency,
		func(stepCtx context.Context) error {
			return s.DB.QueryRow(stepCtx, `SELECT count(DISTINCT entity_id) FILTER(WHERE event_timestamp>=now()-interval '1 minute'),count(DISTINCT entity_id) FILTER(WHERE event_timestamp>=now()-interval '5 minutes'),count(DISTINCT entity_id),count(*),count(*) FILTER(WHERE event_name='page_view') FROM analytics_events WHERE site_id=$1 AND environment=$2 AND event_timestamp>=now()-interval '30 minutes'`, siteID, environment).Scan(&u1, &u5, &u30, &e30, &p30)
		},
		func(stepCtx context.Context) error {
			rows, err := s.DB.Query(stepCtx, `SELECT event_name,count(*),count(DISTINCT entity_id) FROM analytics_events WHERE site_id=$1 AND environment=$2 AND event_timestamp>=now()-interval '30 minutes' GROUP BY 1 ORDER BY 2 DESC LIMIT 8`, siteID, environment)
			if err != nil {
				return err
			}
			topEvents, err = rowsToList(rows, func() (map[string]any, error) {
				var n string
				var c, u int64
				err := rows.Scan(&n, &c, &u)
				return map[string]any{"name": n, "count": c, "users": u}, err
			})
			if err != nil {
				return err
			}
			return rows.Err()
		},
		func(stepCtx context.Context) error {
			rows, err := s.DB.Query(stepCtx, `SELECT coalesce(page_url,'(unknown)'),count(*),count(DISTINCT entity_id) FROM analytics_events WHERE site_id=$1 AND environment=$2 AND event_name='page_view' AND event_timestamp>=now()-interval '30 minutes' GROUP BY 1 ORDER BY 2 DESC LIMIT 8`, siteID, environment)
			if err != nil {
				return err
			}
			topPages, err = rowsToList(rows, func() (map[string]any, error) {
				var n string
				var c, u int64
				err := rows.Scan(&n, &c, &u)
				return map[string]any{"name": n, "count": c, "users": u}, err
			})
			if err != nil {
				return err
			}
			return rows.Err()
		},
		func(stepCtx context.Context) error {
			rows, err := s.DB.Query(stepCtx, `SELECT date_trunc('minute',event_timestamp),count(*),count(*) FILTER(WHERE event_name='page_view') FROM raw_events WHERE site_id=$1 AND environment=$2 AND event_timestamp>=now()-interval '30 minutes' GROUP BY 1 ORDER BY 1`, siteID, environment)
			if err != nil {
				return err
			}
			timeline, err = rowsToList(rows, func() (map[string]any, error) {
				var t time.Time
				var e, p int64
				err := rows.Scan(&t, &e, &p)
				return map[string]any{"time": t, "events": e, "page_views": p}, err
			})
			if err != nil {
				return err
			}
			return rows.Err()
		}); err != nil {
		writeQueryError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"environment": environment, "active_users_1m": u1, "active_users_5m": u5, "active_users_30m": u30, "events_30m": e30, "page_views_30m": p30, "events_per_second": float64(e30) / 1800, "page_views_per_second": float64(p30) / 1800, "top_events": topEvents, "top_pages": topPages, "timeline": timeline})
}

func (s *Server) eventReport(w http.ResponseWriter, r *http.Request) {
	// Every heavy read runs under the analytical deadline. Without it a widened
	// range holds a connection until the browser gives up, and the reader sees a
	// hung page rather than the advice the timeout carries.
	reportCtx, cancelReport := s.analyticalContext(r)
	defer cancelReport()
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	from, to, err := s.dateRange(r, siteID)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	// Grouped by the event and the person first, then by the event. A
	// count(DISTINCT ...) inside a GROUP BY makes PostgreSQL sort the whole
	// period by (event, person); two hash aggregates reach the same rows without
	// a sort, and on two million events that is four seconds against one and a
	// half. The counts add up because each inner group is one person's events of
	// one name.
	rows, err := s.DB.Query(reportCtx, `SELECT event_name,sum(events)::bigint,count(*),sum(conversions)::bigint,max(last_seen)
		FROM (
			SELECT event_name,entity_id,count(*) events,count(*) FILTER(WHERE is_conversion) conversions,max(event_timestamp) last_seen
			FROM analytics_events WHERE site_id=$1 AND environment=$4 AND event_timestamp >= $2 AND event_timestamp < $3
			GROUP BY 1,2
		) per_person
		GROUP BY 1 ORDER BY 2 DESC LIMIT 500`, siteID, from, to, requestEnvironment(r))
	if err != nil {
		writeQueryError(w, err)
		return
	}
	out, listErr := rowsToList(rows, func() (map[string]any, error) {
		var name string
		var count, users, conversions int64
		var last time.Time
		err := rows.Scan(&name, &count, &users, &conversions, &last)
		return map[string]any{"event": name, "count": count, "users": users, "conversions": conversions, "last_seen": last}, err
	})
	if listErr != nil {
		writeQueryError(w, listErr)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) pageReport(w http.ResponseWriter, r *http.Request) {
	// Every heavy read runs under the analytical deadline. Without it a widened
	// range holds a connection until the browser gives up, and the reader sees a
	// hung page rather than the advice the timeout carries.
	reportCtx, cancelReport := s.analyticalContext(r)
	defer cancelReport()
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	from, to, err := s.dateRange(r, siteID)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	rows, err := s.DB.Query(reportCtx, `SELECT coalesce(page_url,'(unknown)'),max(coalesce(page_title,'')),count(*),count(DISTINCT entity_id),count(DISTINCT session_id),count(*) FILTER(WHERE is_conversion) FROM analytics_events WHERE site_id=$1 AND environment=$4 AND event_name='page_view' AND event_timestamp >= $2 AND event_timestamp < $3 GROUP BY page_url ORDER BY 3 DESC LIMIT 500`, siteID, from, to, requestEnvironment(r))
	if err != nil {
		writeQueryError(w, err)
		return
	}
	out, listErr := rowsToList(rows, func() (map[string]any, error) {
		var page, title string
		var views, users, sessions, conversions int64
		err := rows.Scan(&page, &title, &views, &users, &sessions, &conversions)
		return map[string]any{"page": page, "title": title, "views": views, "users": users, "sessions": sessions, "conversions": conversions}, err
	})
	if listErr != nil {
		writeQueryError(w, listErr)
		return
	}
	writeJSON(w, 200, out)
}

// usageDimension is one way of cutting the same period, and both the usage
// screen and the MCP tool that answers the same question cut it. They had a copy
// each, and the copies had drifted: the tool treated a property present but
// empty as its own label where the screen folds it into "(미지정)", it did not
// fall back to the site's service name, and it did not consider element_id when
// naming a button. An operator reading the screen and an agent reading the tool
// were given different answers to the same question, in a place where nobody
// has a chart beside the sentence to notice.
//
// The expressions read $1 as the site, which both queries already bind.
type usageDimension struct {
	// key names the field on the screen's answer; tool is the dimension an MCP
	// caller asks for. They differ because both are published interfaces.
	key, tool, expr string
	clicksOnly      bool
}

var usageDimensions = []usageDimension{
	{key: "networks", tool: "network", expr: "coalesce(network_name,'External / Unclassified')"},
	{key: "departments", tool: "department", expr: "coalesce(nullif(canonical_user_properties->>'department',''),'(미지정)')"},
	{key: "organizations", tool: "organization", expr: "coalesce(nullif(canonical_user_properties->>'organization',''),'(미지정)')"},
	{key: "services", tool: "service", expr: "coalesce(nullif(properties->>'service',''),(SELECT service_name FROM sites WHERE id=$1),'(미지정)')"},
	{key: "features", tool: "feature", expr: "coalesce(nullif(properties->>'feature',''),'(미지정)')"},
	{key: "buttons", tool: "button", expr: "coalesce(nullif(properties->>'button',''),nullif(properties->>'element_text',''),nullif(properties->>'element_id',''),'(미지정)')", clicksOnly: true},
}

// usageDimensionByTool finds the cut an MCP caller asked for.
func usageDimensionByTool(name string) (usageDimension, bool) {
	for _, dimension := range usageDimensions {
		if dimension.tool == name {
			return dimension, true
		}
	}
	return usageDimension{}, false
}

func (s *Server) usageReport(w http.ResponseWriter, r *http.Request) {
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	from, to, err := s.dateRange(r, siteID)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	dims := usageDimensions
	// One scan of the period per dimension, and they used to run one after another:
	// six reads of the same rows, and the screen waited for their sum. They share
	// nothing, so they now run together under the same ceiling every other report
	// uses. Measured over 200,000 events the report went from 2.1s to under 0.6s.
	environment := requestEnvironment(r)
	ctx, cancel := s.analyticalContext(r)
	defer cancel()
	var mu sync.Mutex
	result := map[string]any{}
	steps := make([]func(context.Context) error, 0, len(dims))
	for _, d := range dims {
		steps = append(steps, func(stepCtx context.Context) error {
			query := `SELECT ` + d.expr + ` label,count(*),count(DISTINCT entity_id),count(DISTINCT session_id) FROM analytics_events WHERE site_id=$1 AND environment=$4 AND event_timestamp >= $2 AND event_timestamp < $3`
			if d.clicksOnly {
				query += ` AND event_name='click'`
			}
			query += ` GROUP BY 1 ORDER BY 2 DESC LIMIT 20`
			rows, err := s.DB.Query(stepCtx, query, siteID, from, to, environment)
			if err != nil {
				return err
			}
			list, listErr := rowsToList(rows, func() (map[string]any, error) {
				var label string
				var events, users, sessions int64
				err := rows.Scan(&label, &events, &users, &sessions)
				return map[string]any{"label": label, "events": events, "users": users, "sessions": sessions}, err
			})
			if listErr != nil {
				return listErr
			}
			if err := rows.Err(); err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			result[d.key] = list
			return nil
		})
	}
	if err := insight.RunParallel(ctx, insight.QueryConcurrency, steps...); err != nil {
		writeQueryError(w, err)
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) visitorReport(w http.ResponseWriter, r *http.Request) {
	// Every heavy read runs under the analytical deadline. Without it a widened
	// range holds a connection until the browser gives up, and the reader sees a
	// hung page rather than the advice the timeout carries.
	reportCtx, cancelReport := s.analyticalContext(r)
	defer cancelReport()
	if !s.visitorProfilesGate(w, reportCtx) {
		return
	}
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	from, to, err := s.dateRange(r, siteID)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	rows, err := s.DB.Query(reportCtx, `WITH grouped AS (
		SELECT visitor_id,max(canonical_user_id) user_id,(array_agg(canonical_user_properties ORDER BY event_timestamp DESC))[1] user_properties,min(event_timestamp) first_seen,max(event_timestamp) last_seen,count(*) events,count(DISTINCT session_id) sessions,count(*) FILTER(WHERE is_conversion) conversions
		FROM analytics_events WHERE site_id=$1 AND environment=$4 AND event_timestamp >= $2 AND event_timestamp < $3 GROUP BY visitor_id
	) SELECT g.*,(SELECT count(*) FROM visitor_identities linked WHERE linked.site_id=$1 AND linked.user_id=g.user_id) FROM grouped g ORDER BY g.last_seen DESC LIMIT 500`, siteID, from, to, requestEnvironment(r))
	if err != nil {
		writeQueryError(w, err)
		return
	}
	out, listErr := rowsToList(rows, func() (map[string]any, error) {
		var visitor string
		var user *string
		var props []byte
		var first, last time.Time
		var events, sessions, conversions, linkedVisitors int64
		err := rows.Scan(&visitor, &user, &props, &first, &last, &events, &sessions, &conversions, &linkedVisitors)
		var p any
		_ = json.Unmarshal(props, &p)
		return map[string]any{"visitor_id": visitor, "user_id": user, "user_properties": p, "first_seen": first, "last_seen": last, "events": events, "sessions": sessions, "conversions": conversions, "linked_visitors": linkedVisitors}, err
	})
	if listErr != nil {
		writeQueryError(w, listErr)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) identityReport(w http.ResponseWriter, r *http.Request) {
	// Every heavy read runs under the analytical deadline. Without it a widened
	// range holds a connection until the browser gives up, and the reader sees a
	// hung page rather than the advice the timeout carries.
	reportCtx, cancelReport := s.analyticalContext(r)
	defer cancelReport()
	if !s.visitorProfilesGate(w, reportCtx) {
		return
	}
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	rows, err := s.DB.Query(reportCtx, `SELECT i.user_id,count(*),array_agg(i.visitor_id ORDER BY i.first_seen),min(i.first_seen),min(i.linked_at),max(i.last_seen),coalesce(sum(v.event_count),0),coalesce(sum(v.conversion_count),0)
		FROM visitor_identities i LEFT JOIN visitors v ON v.site_id=i.site_id AND v.visitor_id=i.visitor_id
		WHERE i.site_id=$1 GROUP BY i.user_id ORDER BY max(i.last_seen) DESC LIMIT 500`, siteID)
	if err != nil {
		writeError(w, 500, "QUERY_FAILED", err.Error())
		return
	}
	out, listErr := rowsToList(rows, func() (map[string]any, error) {
		var userID string
		var visitorIDs []string
		var visitors, events, conversions int64
		var firstSeen, linkedAt, lastSeen time.Time
		err := rows.Scan(&userID, &visitors, &visitorIDs, &firstSeen, &linkedAt, &lastSeen, &events, &conversions)
		return map[string]any{"user_id": userID, "visitor_count": visitors, "visitor_ids": visitorIDs, "first_seen": firstSeen, "linked_at": linkedAt, "last_seen": lastSeen, "events": events, "conversions": conversions, "confidence": 1, "source": "identify"}, err
	})
	if listErr != nil {
		writeQueryError(w, listErr)
		return
	}
	writeJSON(w, 200, out)
}

type queryRequest struct {
	SiteID      string       `json:"site_id"`
	Environment string       `json:"environment,omitempty"`
	SegmentID   string       `json:"segment_id,omitempty"`
	Segment     *segmentNode `json:"segment,omitempty"`
	Mode        string       `json:"mode,omitempty"`
	DateRange   struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"date_range"`
	Dimensions []string `json:"dimensions"`
	Metrics    []string `json:"metrics"`
	Filters    []struct {
		Field    string `json:"field"`
		Operator string `json:"operator"`
		Value    any    `json:"value"`
	} `json:"filters"`
	Limit int `json:"limit"`
}

var metricSQL = map[string]string{"events": "count(*)", "users": "count(DISTINCT e.entity_id)", // sessions counts the sessions with activity in the range, which is what a
	// dimensional breakdown needs: sessions that saw a page, arrived from a
	// channel, used a feature. sessions_started counts the ones that began in the
	// range, which is what the overview reports and what makes consecutive periods
	// add up. They differ by the sessions open at the boundary — every session
	// running at midnight — so both exist under names that say which is which.
	"sessions":         "count(DISTINCT e.session_id)",
	"sessions_started": "count(DISTINCT e.session_id) FILTER(WHERE EXISTS(SELECT 1 FROM sessions started WHERE started.site_id=$1 AND started.environment=$4 AND started.session_id=e.session_id AND started.started_at >= $2 AND started.started_at < $3))", "page_views": "count(*) FILTER(WHERE e.event_name='page_view')", "conversions": "count(*) FILTER(WHERE e.is_conversion)", "conversion_users": "count(DISTINCT e.entity_id) FILTER(WHERE e.is_conversion)", "conversion_sessions": "count(DISTINCT e.session_id) FILTER(WHERE e.is_conversion)", "user_conversion_rate": "coalesce(100.0*count(DISTINCT e.entity_id) FILTER(WHERE e.is_conversion)/nullif(count(DISTINCT e.entity_id),0),0)", "session_conversion_rate": "coalesce(100.0*count(DISTINCT e.session_id) FILTER(WHERE e.is_conversion)/nullif(count(DISTINCT e.session_id),0),0)", "revenue": insight.RevenueAmountSQL("e")}

func (s *Server) query(w http.ResponseWriter, r *http.Request) {
	// Every heavy read runs under the analytical deadline. Without it a widened
	// range holds a connection until the browser gives up, and the reader sees a
	// hung page rather than the advice the timeout carries.
	reportCtx, cancelReport := s.analyticalContext(r)
	defer cancelReport()
	var in queryRequest
	if err := decodeJSON(r, &in, 256<<10); err != nil {
		writeError(w, 400, "INVALID_PAYLOAD", err.Error())
		return
	}
	siteID, err := s.resolveSiteKey(reportCtx, in.SiteID)
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	// The environment is settled before the resolver is built: behavioural segment
	// fields are scoped by it, so it cannot still be empty when they compile.
	if !environmentNamePattern.MatchString(in.Environment) {
		in.Environment = "prd"
	}
	resolver, err := s.newDimensionResolver(reportCtx, siteID, in.Environment)
	if err != nil {
		writeQueryError(w, err)
		return
	}
	from, to, err := s.explicitDateRange(reportCtx, siteID, in.DateRange.From, in.DateRange.To)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	plan, planError := s.planAnalyticsQuery(reportCtx, siteID, in, from, to)
	if planError != "" {
		s.createQueryAudit(reportCtx, siteID, in.Environment, in, from, to, plan, "rejected", planError)
		writeError(w, 422, "QUERY_COST_LIMIT", planError)
		return
	}
	started := time.Now()
	auditID := s.createQueryAudit(reportCtx, siteID, in.Environment, in, from, to, plan, "running", "")
	auditComplete := false
	defer func() {
		if !auditComplete {
			s.finishQueryAudit(reportCtx, auditID, started, 0, "failed", "query validation or execution stopped")
		}
	}()
	semanticCount := 0
	for _, metric := range in.Metrics {
		if strings.HasPrefix(metric, "semantic.") {
			semanticCount++
		}
	}
	semanticOnly := semanticCount > 0
	if semanticCount > 0 && semanticCount != len(in.Metrics) {
		writeError(w, 400, "INVALID_QUERY", "semantic metrics cannot be mixed with built-in metrics")
		return
	}
	if semanticOnly {
		if len(in.Dimensions) > 0 {
			writeError(w, 400, "INVALID_QUERY", "semantic metric preview currently requires no dimensions")
			return
		}
		row := map[string]any{}
		columns := []string{}
		for _, metric := range in.Metrics {
			name := strings.TrimPrefix(metric, "semantic.")
			var raw []byte
			if err := s.DB.QueryRow(reportCtx, `SELECT definition FROM semantic_metrics WHERE site_id=$1 AND name=$2 AND status='active'`, siteID, name).Scan(&raw); err != nil {
				writeError(w, 400, "INVALID_METRIC", "semantic metric not found: "+name)
				return
			}
			var definition semanticDefinition
			if err := json.Unmarshal(raw, &definition); err != nil {
				writeError(w, 500, "INVALID_METRIC_DEFINITION", err.Error())
				return
			}
			value, err := s.evaluateSemanticMetric(r, siteID, in.Environment, from, to, definition, 1)
			if err != nil {
				s.finishQueryAudit(reportCtx, auditID, started, 0, "failed", err.Error())
				auditComplete = true
				writeQueryError(w, err)
				return
			}
			row[metric] = value
			columns = append(columns, metric)
		}
		s.finishQueryAudit(reportCtx, auditID, started, 1, "success", "")
		auditComplete = true
		writeJSON(w, 200, map[string]any{"columns": columns, "rows": []map[string]any{row}, "environment": in.Environment, "query": plan})
		return
	}
	selects := []string{}
	groups := []string{}
	columns := []string{}
	for _, d := range in.Dimensions {
		expr, err := resolver.Expression(d, "e")
		if err != nil {
			writeError(w, 400, "INVALID_DIMENSION", err.Error())
			return
		}
		selects = append(selects, "coalesce("+expr+",'(not set)') AS d"+strconv.Itoa(len(groups)+1))
		groups = append(groups, strconv.Itoa(len(selects)))
		columns = append(columns, d)
	}
	for _, m := range in.Metrics {
		expr, ok := metricSQL[m]
		if !ok {
			writeError(w, 400, "INVALID_METRIC", "unsupported metric: "+m)
			return
		}
		selects = append(selects, expr+" AS m"+strconv.Itoa(len(columns)+1))
		columns = append(columns, m)
	}
	if len(in.Metrics) == 0 {
		writeError(w, 400, "INVALID_QUERY", "at least one metric is required")
		return
	}
	args := []any{siteID, from, to, in.Environment}
	where := []string{"e.site_id=$1", "e.event_timestamp >= $2", "e.event_timestamp < $3", "e.environment=$4"}
	if plan.SamplePercent < 100 {
		threshold := int(math.Round(plan.SamplePercent * 100))
		args = append(args, threshold)
		where = append(where, "mod((hashtextextended(e.event_id::text,0) & 9223372036854775807),10000) < $"+strconv.Itoa(len(args)))
	}
	for _, f := range in.Filters {
		part, err := compileSegment(segmentNode{Field: f.Field, Operator: f.Operator, Value: f.Value}, resolver, "e", &args, 0)
		if err != nil {
			writeError(w, 400, "INVALID_FILTER", err.Error())
			return
		}
		where = append(where, part)
	}
	if in.SegmentID != "" {
		definition, err := s.loadSegment(reportCtx, siteID, in.SegmentID)
		if err != nil {
			writeError(w, 400, "INVALID_SEGMENT", err.Error())
			return
		}
		part, err := compileSegment(definition, resolver, "e", &args, 0)
		if err != nil {
			writeError(w, 400, "INVALID_SEGMENT", err.Error())
			return
		}
		where = append(where, part)
	}
	if in.Segment != nil {
		part, err := compileSegment(*in.Segment, resolver, "e", &args, 0)
		if err != nil {
			writeError(w, 400, "INVALID_SEGMENT", err.Error())
			return
		}
		where = append(where, part)
	}
	limit := in.Limit
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	sql := `SELECT ` + strings.Join(selects, ",") + ` FROM analytics_events e WHERE ` + strings.Join(where, " AND ")
	if len(groups) > 0 {
		sql += ` GROUP BY ` + strings.Join(groups, ",")
	}
	sql += ` ORDER BY ` + strconv.Itoa(len(in.Dimensions)+1) + ` DESC LIMIT ` + strconv.Itoa(limit)
	rows, err := s.DB.Query(reportCtx, sql, args...)
	if err != nil {
		s.finishQueryAudit(reportCtx, auditID, started, 0, "failed", err.Error())
		auditComplete = true
		writeError(w, 400, "QUERY_FAILED", err.Error())
		return
	}
	defer rows.Close()
	result := []map[string]any{}
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			// Dropping this row would answer the question with a smaller number
			// than the data holds, and nothing in the response would differ from a
			// period that really was that quiet.
			s.finishQueryAudit(reportCtx, auditID, started, len(result), "failed", err.Error())
			auditComplete = true
			writeQueryError(w, err)
			return
		}
		item := map[string]any{}
		for i, c := range columns {
			item[c] = vals[i]
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		s.finishQueryAudit(reportCtx, auditID, started, len(result), "failed", err.Error())
		auditComplete = true
		writeQueryError(w, err)
		return
	}
	s.finishQueryAudit(reportCtx, auditID, started, len(result), "success", "")
	auditComplete = true
	writeJSON(w, 200, map[string]any{"columns": columns, "rows": result, "environment": in.Environment, "query": plan})
}

// exportRowLimit is how many events one export carries. A reader who receives
// exactly this many has no way to know whether that was all of them, so the file
// says so on its last line.
const exportRowLimit = 100000

// exportEnded writes the last line of an export when it did not simply run out
// of rows.
//
// The header goes out with the first row, so a failure halfway through cannot
// become a 4xx — the response is already a 200 and already a download. What it
// can do is be visible. Without this the file just stopped: a short CSV that
// opens cleanly, with no row missing that anybody could point at, standing in
// for a period that was never fully read.
func exportNote(reason string) []string {
	return []string{"#momento", reason}
}

// csvCell keeps a value from being read as a formula by the spreadsheet that
// opens the export.
//
// Nearly every column here is written by a visitor's browser: the page URL, the
// campaign, the event name, the properties. A cell that starts with "=", "+",
// "-" or "@" is not text to Excel or LibreOffice but a formula, and a formula
// can call out to the network or, through DDE, run a command on the analyst's
// machine — so a page_url of "=HYPERLINK(...)" sent to the collector would go off
// on whoever downloads the events. The apostrophe is what the spreadsheets
// themselves use to say "this is text"; it is only added when the cell would
// otherwise be evaluated, so ids, timestamps and JSON come through untouched.
// Leading whitespace is looked past because some importers trim it first.
func csvCell(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if trimmed == "" {
		return value
	}
	switch trimmed[0] {
	case '=', '+', '-', '@':
		return "'" + value
	}
	return value
}

func (s *Server) exportEvents(w http.ResponseWriter, r *http.Request) {
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	from, to, err := s.dateRange(r, siteID)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	rows, err := s.DB.Query(r.Context(), `SELECT event_id,event_timestamp,event_name,visitor_id,session_id,user_id,page_url,source,medium,campaign,device_type,browser,network_name,properties,environment,contract_version FROM raw_events WHERE site_id=$1 AND environment=$4 AND event_timestamp >= $2 AND event_timestamp < $3 ORDER BY event_timestamp LIMIT `+strconv.Itoa(exportRowLimit), siteID, from, to, requestEnvironment(r))
	if err != nil {
		writeError(w, 500, "EXPORT_FAILED", err.Error())
		return
	}
	defer rows.Close()
	format := r.URL.Query().Get("format")
	if format == "json" {
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Content-Disposition", `attachment; filename="momento-events.ndjson"`)
		enc := json.NewEncoder(w)
		written := 0
		var readErr error
		for rows.Next() {
			vals, valueErr := rows.Values()
			if valueErr != nil {
				// The rows are indexed by position just below. A discarded error
				// leaves vals nil, and the next line reads vals[13] off it.
				readErr = valueErr
				break
			}
			properties := vals[13]
			if raw, ok := properties.([]byte); ok {
				properties = json.RawMessage(raw)
			}
			_ = enc.Encode(map[string]any{"event_id": exportUUID(vals[0]), "timestamp": vals[1], "event_name": vals[2], "visitor_id": vals[3], "session_id": vals[4], "user_id": vals[5], "page_url": vals[6], "source": vals[7], "medium": vals[8], "campaign": vals[9], "device_type": vals[10], "browser": vals[11], "network": vals[12], "properties": properties, "environment": vals[14], "contract_version": vals[15]})
			written++
		}
		if readErr == nil {
			readErr = rows.Err()
		}
		if note := exportOutcome(readErr, written); note != "" {
			_ = enc.Encode(map[string]any{"momento_export": note})
		}
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="momento-events.csv"`)
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
	written := 0
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"event_id", "timestamp", "event_name", "visitor_id", "session_id", "user_id", "page_url", "source", "medium", "campaign", "device_type", "browser", "network", "properties", "environment", "contract_version"})
	var readErr error
	for rows.Next() {
		vals, valueErr := rows.Values()
		if valueErr != nil {
			readErr = valueErr
			break
		}
		record := make([]string, len(vals))
		for i, v := range vals {
			if v != nil {
				switch x := v.(type) {
				case []byte:
					record[i] = string(x)
				case [16]byte:
					record[i] = uuid.UUID(x).String()
				case uuid.UUID:
					record[i] = x.String()
				default:
					record[i] = fmt.Sprint(x)
				}
				record[i] = csvCell(record[i])
			}
		}
		_ = cw.Write(record)
		written++
	}
	if readErr == nil {
		readErr = rows.Err()
	}
	if note := exportOutcome(readErr, written); note != "" {
		_ = cw.Write(exportNote(note))
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		s.Logger.Error("export truncated while writing", "error", err, "rows", written)
	}
}

// exportOutcome says why an export stopped, when the reason is not "there were
// no more events".
//
// Two ways a file ends short and looks whole. The read can fail partway, which
// the loop above cannot report because the response is already a 200 with rows
// in it. And the row limit can be reached, which is not a failure at all — but a
// reader holding exactly the limit has no way to tell a complete export from a
// cut one, and the difference is a period they think they have.
func exportOutcome(err error, written int) string {
	if err != nil {
		return "export stopped after " + strconv.Itoa(written) + " events and did not finish: " + err.Error()
	}
	if written >= exportRowLimit {
		return "export reached its limit of " + strconv.Itoa(exportRowLimit) +
			" events, so this is not the whole period. Narrow the range and export again."
	}
	return ""
}
func exportUUID(value any) any {
	switch current := value.(type) {
	case [16]byte:
		return uuid.UUID(current).String()
	case uuid.UUID:
		return current.String()
	default:
		return value
	}
}

type funnelRequest struct {
	SiteID        string       `json:"site_id"`
	Environment   string       `json:"environment,omitempty"`
	From          string       `json:"from"`
	To            string       `json:"to"`
	Mode          string       `json:"mode,omitempty"`
	WithinMinutes int          `json:"within_minutes,omitempty"`
	SegmentID     string       `json:"segment_id,omitempty"`
	Segment       *segmentNode `json:"segment,omitempty"`
	// CompareSegmentIDs runs the same funnel for each segment next to the baseline,
	// which is how a flat overall rate becomes "which group is stuck, and where".
	CompareSegmentIDs []string `json:"compare_segment_ids,omitempty"`
	Steps             []struct {
		Name    string        `json:"name"`
		Event   string        `json:"event"`
		Filters []segmentNode `json:"filters,omitempty"`
	} `json:"steps"`
}

func (s *Server) funnel(w http.ResponseWriter, r *http.Request) {
	var in funnelRequest
	if err := decodeJSON(r, &in, 128<<10); err != nil {
		writeError(w, 400, "INVALID_PAYLOAD", err.Error())
		return
	}
	if len(in.Steps) < 2 || len(in.Steps) > 10 {
		writeError(w, 400, "INVALID_STEPS", "funnel requires 2 to 10 steps")
		return
	}
	siteID, siteErr := s.resolveSiteKey(r.Context(), in.SiteID)
	if siteErr != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	if !environmentNamePattern.MatchString(in.Environment) {
		in.Environment = "prd"
	}
	resolver, err := s.newDimensionResolver(r.Context(), siteID, in.Environment)
	if err != nil {
		writeError(w, 500, "QUERY_FAILED", err.Error())
		return
	}
	from, to, err := s.explicitDateRange(r.Context(), siteID, in.From, in.To)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	if in.Mode == "" {
		in.Mode = "closed"
	}
	if in.Mode != "closed" && in.Mode != "open" {
		writeError(w, 400, "INVALID_MODE", "funnel mode must be closed or open")
		return
	}
	if in.WithinMinutes < 0 || in.WithinMinutes > 525600 {
		writeError(w, 400, "INVALID_WINDOW", "within_minutes must be between 0 and 525600")
		return
	}
	if len(in.CompareSegmentIDs) > 3 {
		writeError(w, 400, "TOO_MANY_SEGMENTS", "compare_segment_ids accepts at most 3 segments")
		return
	}
	cohorts := []funnelCohort{{Key: "baseline", Label: "전체"}}
	for _, id := range in.CompareSegmentIDs {
		definition, err := s.loadSegment(r.Context(), siteID, id)
		if err != nil {
			writeError(w, 400, "INVALID_SEGMENT", err.Error())
			return
		}
		name, _ := s.segmentName(r.Context(), siteID, id)
		cohorts = append(cohorts, funnelCohort{Key: id, Label: name, Definition: &definition})
	}
	// Comparing three cohorts runs three funnels, so the whole comparison shares
	// one deadline instead of multiplying the cost of a wide range.
	ctx, cancel := s.analyticalContext(r)
	defer cancel()
	// Each cohort is the same funnel over different people, so they are
	// independent reads. Results are written into a fixed slot rather than
	// appended, because the comparison reads better with the baseline first and a
	// stable column order.
	series := make([]map[string]any, len(cohorts))
	steps := make([][]map[string]any, len(cohorts))
	parallelSteps := make([]func(context.Context) error, 0, len(cohorts))
	for index, cohort := range cohorts {
		index, cohort := index, cohort
		parallelSteps = append(parallelSteps, func(stepCtx context.Context) error {
			result, err := s.runFunnelContext(stepCtx, siteID, in, resolver, cohort.Definition)
			if err != nil {
				return err
			}
			steps[index] = result
			series[index] = map[string]any{"key": cohort.Key, "label": cohort.Label, "steps": result, "entered": funnelEntered(result), "completion_rate": funnelCompletion(result)}
			return nil
		})
	}
	if err := insight.RunParallel(ctx, insight.QueryConcurrency, parallelSteps...); err != nil {
		writeQueryError(w, err)
		return
	}
	baseline := steps[0]
	response := map[string]any{"steps": baseline, "from": from, "to": to, "mode": in.Mode, "within_minutes": in.WithinMinutes}
	if len(cohorts) > 1 {
		response["series"] = series
		response["comparison"] = compareFunnelSeries(series)
	}
	writeJSON(w, 200, response)
}

// funnelCohort is one column of a comparison: the baseline, or one segment.
type funnelCohort struct {
	Key        string
	Label      string
	Definition *segmentNode
}

func (s *Server) segmentName(ctx context.Context, siteID uuid.UUID, id string) (string, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return id, err
	}
	var name string
	if err := s.DB.QueryRow(ctx, `SELECT name FROM segments WHERE id=$1 AND site_id=$2`, parsed, siteID).Scan(&name); err != nil {
		return id, err
	}
	return name, nil
}

// runFunnel evaluates the funnel for one cohort. Every cohort shares the same steps,
// window and mode so the columns stay comparable.
func (s *Server) runFunnelContext(ctx context.Context, siteID uuid.UUID, in funnelRequest, resolver dimensionResolver, cohort *segmentNode) ([]map[string]any, error) {
	from, to, err := s.explicitDateRange(ctx, siteID, in.From, in.To)
	if err != nil {
		return nil, err
	}
	args := []any{siteID, from, to, in.Environment}
	baseWhere := []string{"e.site_id=$1", "e.event_timestamp >= $2", "e.event_timestamp < $3", "e.environment=$4"}
	if in.SegmentID != "" {
		definition, err := s.loadSegment(ctx, siteID, in.SegmentID)
		if err != nil {
			return nil, err
		}
		part, err := compileSegment(definition, resolver, "e", &args, 0)
		if err != nil {
			return nil, err
		}
		baseWhere = append(baseWhere, part)
	}
	if in.Segment != nil {
		part, err := compileSegment(*in.Segment, resolver, "e", &args, 0)
		if err != nil {
			return nil, err
		}
		baseWhere = append(baseWhere, part)
	}
	if cohort != nil {
		part, err := compileSegment(*cohort, resolver, "e", &args, 0)
		if err != nil {
			return nil, err
		}
		baseWhere = append(baseWhere, part)
	}
	ctes := []string{`base AS (SELECT e.*,e.entity_id entity FROM analytics_events e WHERE ` + strings.Join(baseWhere, " AND ") + `)`}
	for i, step := range in.Steps {
		if strings.TrimSpace(step.Event) == "" {
			return nil, fmt.Errorf("every funnel step requires an event")
		}
		args = append(args, step.Event)
		param := len(args)
		name := fmt.Sprintf("s%d", i+1)
		conditions := []string{fmt.Sprintf("b.event_name=$%d", param)}
		for _, filter := range step.Filters {
			part, err := compileSegment(filter, resolver, "b", &args, 0)
			if err != nil {
				return nil, err
			}
			conditions = append(conditions, part)
		}
		conditionSQL := strings.Join(conditions, " AND ")
		if i == 0 || in.Mode == "open" {
			ctes = append(ctes, fmt.Sprintf(`%s AS (SELECT b.entity,min(b.event_timestamp) t FROM base b WHERE %s GROUP BY b.entity)`, name, conditionSQL))
		} else {
			prev := fmt.Sprintf("s%d", i)
			windowSQL := ""
			if in.WithinMinutes > 0 {
				args = append(args, in.WithinMinutes)
				windowSQL = fmt.Sprintf(" AND b.event_timestamp<=p.t+make_interval(mins=>$%d)", len(args))
			}
			ctes = append(ctes, fmt.Sprintf(`%s AS (SELECT p.entity,min(b.event_timestamp) t FROM %s p LEFT JOIN base b ON b.entity=p.entity AND %s AND b.event_timestamp>=p.t%s WHERE p.t IS NOT NULL GROUP BY p.entity)`, name, prev, conditionSQL, windowSQL))
		}
	}
	parts := []string{}
	for i := range in.Steps {
		name := fmt.Sprintf("s%d", i+1)
		if i == 0 || in.Mode == "open" {
			parts = append(parts, fmt.Sprintf(`SELECT %d step,count(t) users,0::double precision avg_seconds FROM %s`, i+1, name))
		} else {
			prev := fmt.Sprintf("s%d", i)
			parts = append(parts, fmt.Sprintf(`SELECT %d step,count(c.t) users,coalesce(avg(extract(epoch from(c.t-p.t))) FILTER(WHERE c.t IS NOT NULL),0)::double precision avg_seconds FROM %s c JOIN %s p USING(entity)`, i+1, name, prev))
		}
	}
	sql := `WITH ` + strings.Join(ctes, ",") + " " + strings.Join(parts, " UNION ALL ") + ` ORDER BY step`
	rows, err := s.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	var first int64
	for rows.Next() {
		var index int
		var users int64
		var seconds float64
		if err := rows.Scan(&index, &users, &seconds); err != nil {
			return nil, err
		}
		if index == 1 {
			first = users
		}
		prevUsers := first
		if len(out) > 0 {
			prevUsers = out[len(out)-1]["users"].(int64)
		}
		rate := float64(0)
		if prevUsers > 0 {
			rate = float64(users) * 100 / float64(prevUsers)
		}
		out = append(out, map[string]any{"step": index, "name": in.Steps[index-1].Name, "event": in.Steps[index-1].Event, "users": users, "step_conversion_rate": rate, "overall_conversion_rate": func() float64 {
			if first == 0 {
				return 0
			}
			return float64(users) * 100 / float64(first)
		}(), "avg_seconds": seconds})
	}
	return out, rows.Err()
}

func (s *Server) pathReport(w http.ResponseWriter, r *http.Request) {
	// Every heavy read runs under the analytical deadline. Without it a widened
	// range holds a connection until the browser gives up, and the reader sees a
	// hung page rather than the advice the timeout carries.
	reportCtx, cancelReport := s.analyticalContext(r)
	defer cancelReport()
	siteID, err := s.resolveSite(r, "siteID")
	if err != nil {
		writeError(w, 404, "UNKNOWN_SITE", "site not found")
		return
	}
	from, to, err := s.dateRange(r, siteID)
	if err != nil {
		writeRangeError(w, err)
		return
	}
	view, err := normalizePathView(r.URL.Query().Get("view"))
	if err != nil {
		writeError(w, 400, "INVALID_PATH_VIEW", err.Error())
		return
	}
	includeSystem := r.URL.Query().Get("include_system") == "true"
	rows, err := s.DB.Query(reportCtx, `WITH seq AS (
		SELECT session_id,
			CASE WHEN event_name='page_view' THEN coalesce(nullif(btrim(page_url),''),'(unknown page)') ELSE event_name END node,
			lead(CASE WHEN event_name='page_view' THEN coalesce(nullif(btrim(page_url),''),'(unknown page)') ELSE event_name END) OVER(PARTITION BY session_id ORDER BY event_timestamp,id) next_node
		FROM raw_events
		WHERE site_id=$1 AND environment=$4 AND event_timestamp >= $2 AND event_timestamp < $3
			AND ($5='all' OR ($5='pages' AND event_name='page_view') OR ($5='events' AND event_name<>'page_view'))
			AND ($6 OR event_name NOT IN ('user_engagement','web_vital'))
	)
	SELECT node,next_node,count(*)
	FROM seq
	WHERE next_node IS NOT NULL AND node<>next_node
	GROUP BY 1,2 ORDER BY 3 DESC LIMIT 80`, siteID, from, to, requestEnvironment(r), view, includeSystem)
	if err != nil {
		writeError(w, 500, "QUERY_FAILED", err.Error())
		return
	}
	out, listErr := rowsToList(rows, func() (map[string]any, error) {
		var source, target string
		var count int64
		err := rows.Scan(&source, &target, &count)
		return map[string]any{"source": source, "target": target, "count": count}, err
	})
	if listErr != nil {
		writeQueryError(w, listErr)
		return
	}
	writeJSON(w, 200, out)
}

func normalizePathView(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "all", nil
	}
	switch value {
	case "all", "pages", "events":
		return value, nil
	default:
		return "", fmt.Errorf("view must be one of all, pages, or events")
	}
}
