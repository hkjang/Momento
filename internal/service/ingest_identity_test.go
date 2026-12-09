package service

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hkjang/Momento/internal/auth"
	"github.com/hkjang/Momento/internal/database"
	"github.com/hkjang/Momento/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The worker stopped rewriting a visitor's summary rows on every identified
// event, stopped anti-joining every profile of the site to find orphans, and
// started counting data quality in memory until the batch commits. Each of
// those is a change to how the answer is reached, not to the answer, and this
// test holds the answer still: a visitor who signs in as one person and then as
// another ends up attributed to the second everywhere, the first person's
// profile goes away, and every counter matches what was sent.
func TestIdentifiedIngestKeepsItsAnswers(t *testing.T) {
	dsn := os.Getenv("MOMENTO_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("MOMENTO_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	const slug = "ingest-identity-test"
	const siteKey = "SITE_INGEST_IDENTITY"
	const serverKey = "mom_server_ingest_identity"
	_, _ = pool.Exec(ctx, `DELETE FROM organizations WHERE slug=$1`, slug)
	var siteID uuid.UUID
	if err := pool.QueryRow(ctx, `WITH org AS (INSERT INTO organizations(name,slug) VALUES('Ingest Identity',$1) RETURNING id),
		ws AS (INSERT INTO workspaces(organization_id,name) SELECT id,'Workspace' FROM org RETURNING id)
		INSERT INTO sites(workspace_id,site_key,name,service_name,tracking_key_hash,tracking_key_prefix,server_api_key_hash,server_api_key_prefix,allowed_domains,timezone)
		SELECT id,$2,'Ingest Identity','Ingest Identity','hash','pfx',$3,'pfx',ARRAY['portal.internal'],'Asia/Seoul' FROM ws RETURNING id`,
		slug, siteKey, auth.HashToken(serverKey)).Scan(&siteID); err != nil {
		t.Fatalf("site for this test: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM organizations WHERE slug=$1`, slug) })
	if _, err := pool.Exec(ctx, `INSERT INTO site_environments(site_id,name,label) VALUES($1,'prd','Production') ON CONFLICT DO NOTHING`, siteID); err != nil {
		t.Fatalf("environment: %v", err)
	}

	collector := CollectorService{DB: pool}
	worker := Worker{DB: pool}
	base := time.Now().Add(-10 * time.Minute)
	send := func(userID, session string, at time.Time, ids ...string) {
		t.Helper()
		request := model.CollectRequest{SiteID: siteKey, TrackingKey: serverKey, VisitorID: "visitor-1", SessionID: session, UserID: userID}
		request.Context.Page.URL = "https://portal.internal/home"
		for index, id := range ids {
			request.Events = append(request.Events, model.IncomingEvent{ID: id, Name: "page_view", Timestamp: at.Add(time.Duration(index) * time.Second).UnixMilli()})
		}
		if _, err := collector.Accept(ctx, request, "", "10.0.0.1", "Mozilla/5.0"); err != nil {
			t.Fatalf("accept: %v", err)
		}
		if err := worker.ProcessPending(ctx); err != nil {
			t.Fatalf("process: %v", err)
		}
	}
	first := []string{uuid.NewString(), uuid.NewString(), uuid.NewString()}
	send("alice", "session-1", base, first...)
	send("bob", "session-2", base.Add(5*time.Minute), uuid.NewString(), uuid.NewString())
	// The same three events again: duplicates, counted but not stored.
	send("bob", "session-2", base, first...)

	var profiles []string
	rows, err := pool.Query(ctx, `SELECT user_id FROM identified_users WHERE site_id=$1 ORDER BY user_id`, siteID)
	if err != nil {
		t.Fatalf("read profiles: %v", err)
	}
	for rows.Next() {
		var user string
		if err := rows.Scan(&user); err != nil {
			t.Fatalf("scan profile: %v", err)
		}
		profiles = append(profiles, user)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read profiles: %v", err)
	}
	if len(profiles) != 1 || profiles[0] != "bob" {
		t.Fatalf("profiles = %v, want only bob: the visitor left alice, who has no other visitor", profiles)
	}
	for _, table := range []string{"visitors", "visitor_sessions", "daily_site_visitors", "daily_site_sessions"} {
		var stale int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM `+table+` WHERE site_id=$1 AND visitor_id='visitor-1' AND user_id IS DISTINCT FROM 'bob'`, siteID).Scan(&stale); err != nil {
			t.Fatalf("read %s: %v", table, err)
		}
		if stale != 0 {
			t.Errorf("%s has %d rows for the visitor that do not name bob", table, stale)
		}
	}

	var received, accepted, duplicates, missingUser int64
	if err := pool.QueryRow(ctx, `SELECT coalesce(sum(received),0),coalesce(sum(accepted),0),coalesce(sum(duplicates),0),coalesce(sum(missing_user_id),0)
		FROM data_quality_daily WHERE site_id=$1 AND event_name='page_view'`, siteID).Scan(&received, &accepted, &duplicates, &missingUser); err != nil {
		t.Fatalf("read quality: %v", err)
	}
	if received != 8 || accepted != 5 || duplicates != 3 || missingUser != 0 {
		t.Fatalf("quality received=%d accepted=%d duplicates=%d missing_user=%d, want 8, 5, 3 and 0", received, accepted, duplicates, missingUser)
	}
	var stored int64
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM raw_events WHERE site_id=$1`, siteID).Scan(&stored); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if stored != 5 {
		t.Fatalf("stored %d events, want 5", stored)
	}
}
