package httpapi

import (
	"context"
	"testing"
	"time"

	"github.com/hkjang/Momento/internal/service"
)

// The console's default period became the last three days. Drawn by the day that
// is three points, so the console asks for granularity=auto and gets hours; and a
// period that ends today is still running, so its comparison has to stop at the
// same point of the previous one or every morning reads as a fall.
func TestAShortPeriodIsDrawnByTheHourAndComparedLikeForLike(t *testing.T) {
	pool := testPool(t)
	f := seed(t, pool)
	ctx := context.Background()
	location, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatalf("load the site timezone: %v", err)
	}
	// Two visits yesterday at 09:00 and one at 21:00, on the site with no other
	// events, so every hour but those two must read as zero.
	yesterday := time.Now().In(location).AddDate(0, 0, -1)
	morning := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 9, 10, 0, 0, location)
	evening := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 21, 10, 0, 0, location)
	f.deliver(t, f.otherKey, "short-v-1", morning, []string{"page_view"})
	f.deliver(t, f.otherKey, "short-v-2", morning, []string{"page_view", "click"})
	f.deliver(t, f.otherKey, "short-v-3", evening, []string{"page_view"})
	if err := (service.Worker{DB: pool}).ProcessPending(ctx); err != nil {
		t.Fatalf("drain the inbox: %v", err)
	}

	from, to := f.siteDate(t, -2), f.siteDate(t, 0)
	path := "/api/v1/sites/" + f.otherKey + "/overview?from=" + from + "&to=" + to

	// Without asking, the series stays daily: API callers read it by date.
	plain := f.get(t, path)
	if plain["granularity"] != "day" {
		t.Fatalf("granularity without asking = %v, want day", plain["granularity"])
	}
	if days, _ := plain["trend"].([]any); len(days) != 3 {
		t.Fatalf("daily series has %d entries for a three day period, want 3 including the days with nothing", len(days))
	}

	report := f.get(t, path+"&granularity=auto")
	if report["granularity"] != "hour" {
		t.Fatalf("granularity = %v, want hour for three days", report["granularity"])
	}
	trend, _ := report["trend"].([]any)
	now := time.Now().In(location)
	// Two whole days and today's hours so far: nothing after now.
	want := 48 + now.Hour() + 1
	if len(trend) != want {
		t.Fatalf("hourly series has %d buckets, want %d (48 for the two finished days and %d for today up to now)", len(trend), want, now.Hour()+1)
	}
	byHour := map[string]map[string]any{}
	for _, item := range trend {
		entry := item.(map[string]any)
		byHour[entry["date"].(string)] = entry
	}
	nineAM := morning.Format("2006-01-02") + "T09:00"
	ninePM := evening.Format("2006-01-02") + "T21:00"
	if got := byHour[nineAM]["users"]; got != float64(2) {
		t.Fatalf("users at %s = %v, want 2", nineAM, got)
	}
	if got := byHour[nineAM]["events"]; got != float64(3) {
		t.Fatalf("events at %s = %v, want 3", nineAM, got)
	}
	if got := byHour[ninePM]["page_views"]; got != float64(1) {
		t.Fatalf("page views at %s = %v, want 1", ninePM, got)
	}
	noon := morning.Format("2006-01-02") + "T12:00"
	if entry, ok := byHour[noon]; !ok || entry["events"] != float64(0) {
		t.Fatalf("an hour with nothing in it must be present as zero, got %v", entry)
	}

	// The period ends today, so it is running: the comparison is cut at now.
	if report["comparison_partial"] != true {
		t.Fatalf("comparison_partial = %v for a period that ends today", report["comparison_partial"])
	}
	previousTo, err := time.Parse(time.RFC3339, report["previous_to"].(string))
	if err != nil {
		t.Fatalf("previous_to: %v", err)
	}
	wantTo := now.Truncate(time.Minute).AddDate(0, 0, -3)
	if diff := previousTo.Sub(wantTo); diff < -time.Minute || diff > time.Minute {
		t.Fatalf("previous_to = %s, want three days before now (%s)", previousTo.In(location), wantTo)
	}

	// A finished period is compared whole.
	finished := f.get(t, "/api/v1/sites/"+f.otherKey+"/overview?from="+f.siteDate(t, -4)+"&to="+f.siteDate(t, -2))
	if finished["comparison_partial"] != false {
		t.Fatalf("comparison_partial = %v for a period that ended yesterday", finished["comparison_partial"])
	}
}
