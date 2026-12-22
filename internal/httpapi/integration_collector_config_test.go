package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The collector keeps a site's configuration between requests. An administrator
// who tightens it has to see that count from the next event, not after the time
// it is kept for.
func TestAConfigurationChangeReachesTheCollectorAtOnce(t *testing.T) {
	pool := testPool(t)
	f := seed(t, pool)
	handler := f.server.Handler()
	send := func(origin string) int {
		body := fmt.Sprintf(`{"site_id":%q,"environment":"prd","visitor_id":"v","session_id":"s","events":[{"id":"e%d","name":"click","timestamp":%d}]}`, f.siteKey, time.Now().UnixNano(), time.Now().UnixMilli())
		request := httptest.NewRequest(http.MethodPost, "/collect/v1/events", strings.NewReader(body))
		request.Header.Set("Origin", origin)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Code
	}
	const origin = "https://portal.internal"
	if code := send(origin); code != http.StatusAccepted {
		t.Fatalf("before the change: %d", code)
	}

	// Written behind the server's back it is not noticed yet, which is what shows
	// the configuration is being kept at all.
	if _, err := pool.Exec(t.Context(), `UPDATE sites SET active=false WHERE site_key=$1`, f.siteKey); err != nil {
		t.Fatal(err)
	}
	if code := send(origin); code != http.StatusAccepted {
		t.Fatalf("the site was read again for the next request: %d", code)
	}

	// Any write through the console makes it look again.
	f.do(t, http.MethodPost, "/api/v1/query", fmt.Sprintf(`{"site_id":%q,"environment":"prd","date_range":{"from":%q,"to":%q},"dimensions":[],"metrics":["users"],"limit":1}`, f.otherKey, f.siteDate(t, -1), f.siteDate(t, 0)))
	if code := send(origin); code != http.StatusNotFound {
		t.Fatalf("a site that was switched off still accepts events: %d", code)
	}
}
