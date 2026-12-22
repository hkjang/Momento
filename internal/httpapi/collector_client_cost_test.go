package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hkjang/Momento/internal/service"
)

// What a measured application pays for the tracker is decided here as much as in
// the script: whether the browser may keep the file, and whether it has to ask
// permission before every delivery.
func TestTheTrackerIsCachedAndReachableFromOtherOrigins(t *testing.T) {
	t.Parallel()

	server := &Server{Web: fstest.MapFS{
		"index.html":         {Data: []byte("<html></html>")},
		"tracker.js":         {Data: []byte("window.analytics={}")},
		"assets/app-1a2b.js": {Data: []byte("export{}")},
	}}
	get := func(path string) http.Header {
		recorder := httptest.NewRecorder()
		server.spaHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", path, recorder.Code)
		}
		return recorder.Header()
	}
	tracker := get("/tracker.js")
	if got := tracker.Get("Cache-Control"); !strings.Contains(got, "max-age=3600") || strings.Contains(got, "immutable") {
		t.Fatalf("tracker Cache-Control = %q: it must be reused, and an upgrade must still reach it", got)
	}
	if got := tracker.Get("Cross-Origin-Resource-Policy"); got != "cross-origin" {
		t.Fatalf("tracker Cross-Origin-Resource-Policy = %q", got)
	}
	if got := get("/assets/app-1a2b.js").Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Fatalf("hashed asset Cache-Control = %q", got)
	}
	if got := get("/").Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("index Cache-Control = %q, want no-cache so a release is picked up", got)
	}
}

func TestThePreflightAnswerIsRemembered(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/collect/v1/events", nil)
	request.Header.Set("Origin", "https://service.internal")
	(&Server{}).collectOptions(recorder, request)
	if got := recorder.Header().Get("Access-Control-Max-Age"); got != "7200" {
		t.Fatalf("Access-Control-Max-Age = %q, want 7200", got)
	}
}

// The tracker drops what is answered with a 400 and keeps what is answered with a
// 503, so a database that is down has to be the second.
func TestAnUnreachableDatabaseIsNotTheEventsFault(t *testing.T) {
	t.Parallel()

	pool, err := pgxpool.New(context.Background(), "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	server := &Server{DB: pool, Collector: service.CollectorService{DB: pool}, Limiter: newRateLimiter(100), Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	body := `{"site_id":"SITE","visitor_id":"v","session_id":"s","events":[{"id":"e","name":"click","timestamp":1}]}`
	request := httptest.NewRequest(http.MethodPost, "/collect/v1/events", strings.NewReader(body))
	request.Header.Set("Origin", "https://service.internal")
	request.Header.Set("Content-Type", "text/plain;charset=UTF-8")
	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
	defer cancel()
	recorder := httptest.NewRecorder()
	server.collect(recorder, request.WithContext(ctx))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d %s, want 503", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "127.0.0.1") {
		t.Fatalf("the answer names the database host: %s", recorder.Body.String())
	}
}
