package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hkjang/Momento/internal/database"
	"github.com/hkjang/Momento/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// partitionedPool is a database of its own, because splitting the shared one
// would change what every other test runs against.
func partitionedPool(t *testing.T, name string) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("MOMENTO_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("MOMENTO_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	admin, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	drop := fmt.Sprintf(`DROP DATABASE IF EXISTS %q WITH (FORCE)`, name)
	for _, statement := range []string{drop, fmt.Sprintf(`CREATE DATABASE %q`, name)} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	config := admin.Config().Copy()
	config.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), drop)
		admin.Close()
	})
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := database.PartitionEvents(ctx, pool, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	return pool
}

func partitionedSite(t *testing.T, pool *pgxpool.Pool, key string, months int) uuid.UUID {
	t.Helper()
	site := uuid.New()
	batch := &pgx.Batch{}
	batch.Queue(`INSERT INTO organizations(id,name,slug) SELECT gen_random_uuid(),'o','o' WHERE NOT EXISTS(SELECT 1 FROM organizations)`)
	batch.Queue(`INSERT INTO workspaces(organization_id,name) SELECT id,'w' FROM organizations WHERE NOT EXISTS(SELECT 1 FROM workspaces) LIMIT 1`)
	batch.Queue(`INSERT INTO sites(id,workspace_id,site_key,name,tracking_key_hash,tracking_key_prefix,server_api_key_hash,server_api_key_prefix) SELECT $1,id,$2,$2,$2,$2,$2,$2 FROM workspaces LIMIT 1`, site, key)
	batch.Queue(`INSERT INTO site_environments(site_id,name,label) VALUES($1,'prd','prd') ON CONFLICT DO NOTHING`, site)
	batch.Queue(`INSERT INTO retention_policies(site_id,raw_event_months) VALUES($1,$2) ON CONFLICT(site_id) DO UPDATE SET raw_event_months=excluded.raw_event_months`, site, months)
	if err := pool.SendBatch(t.Context(), batch).Close(); err != nil {
		t.Fatal(err)
	}
	return site
}

// No index covers all the months, so nothing but the worker keeps an event that
// is delivered twice from being counted twice. The two deliveries here disagree
// about the time, which is what puts them in different partitions, and two
// instances take them at the same moment.
func TestAnEventIsStoredOnceAcrossPartitions(t *testing.T) {
	pool := partitionedPool(t, "momento_partition_ingest")
	site := partitionedSite(t, pool, "SITE_ONCE", 13)
	ctx := t.Context()
	leaves, err := database.EventLeaves(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	// The next month starts tomorrow, as far as this table is concerned.
	var monthly string
	for _, leaf := range leaves {
		if leaf.From != nil {
			monthly = leaf.Name
			break
		}
	}
	split := time.Now().UTC().Add(6 * time.Hour).Format("2006-01-02 15:04:05+00")
	for _, statement := range []string{
		`ALTER TABLE raw_events DETACH PARTITION raw_events_history`,
		`ALTER TABLE raw_events DETACH PARTITION ` + monthly,
		`ALTER TABLE raw_events ATTACH PARTITION raw_events_history FOR VALUES FROM (MINVALUE) TO ('` + split + `')`,
		`ALTER TABLE raw_events ATTACH PARTITION ` + monthly + ` FOR VALUES FROM ('` + split + `') TO ('` + leavesEnd(leaves, monthly) + `')`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	// One batch of deliveries, then the same events again as the next batches, so
	// that the instances hold the same events at the same time.
	ids := make([]string, inboxBatchSize)
	for i := range ids {
		ids[i] = uuid.NewString()
	}
	for round := range 6 {
		for i, id := range ids {
			at := time.Now()
			if (i+round)%2 == 1 {
				at = at.Add(12 * time.Hour)
			}
			payload := model.InboxPayload{UserAgent: "Mozilla/5.0", ReceivedUnix: time.Now().UnixMilli(), Request: model.CollectRequest{
				Environment: "prd", VisitorID: fmt.Sprint("v", i), SessionID: fmt.Sprint("s", round, "-", i),
				Events: []model.IncomingEvent{{ID: id, Name: fmt.Sprintf("click_%d", round), Timestamp: at.UnixMilli()}},
			}}
			body, _ := json.Marshal(payload)
			if _, err := pool.Exec(ctx, `INSERT INTO event_inbox(site_id,payload) VALUES($1,$2)`, site, body); err != nil {
				t.Fatal(err)
			}
		}
	}
	events := len(ids)
	var wait sync.WaitGroup
	for range 6 {
		wait.Go(func() {
			for {
				n, err := (Worker{DB: pool}).processBatchCount(ctx)
				if err != nil {
					t.Error(err)
				}
				if n == 0 || err != nil {
					return
				}
			}
		})
	}
	wait.Wait()
	var stored, distinct, tables, pending int
	if err := pool.QueryRow(ctx, `SELECT count(*),count(DISTINCT event_id),count(DISTINCT tableoid),(SELECT count(*) FROM event_inbox WHERE processed_at IS NULL OR last_error IS NOT NULL) FROM raw_events`).Scan(&stored, &distinct, &tables, &pending); err != nil {
		t.Fatal(err)
	}
	if stored != events || distinct != events || pending != 0 {
		t.Fatalf("%d events were stored as %d rows (%d distinct), %d deliveries failed", events, stored, distinct, pending)
	}
	if tables != 2 {
		t.Fatalf("stored in %d tables, so nothing here crossed a partition", tables)
	}
}

func leavesEnd(leaves []database.EventLeaf, name string) string {
	for _, leaf := range leaves {
		if leaf.Name == name {
			return leaf.To.UTC().Format("2006-01-02 15:04:05+00")
		}
	}
	return ""
}

// Retention deletes by ctid, which is only an address inside one partition. Both
// partitions here are filled from the start, so their rows have the same ctids.
func TestRetentionTakesOnlyWhatExpiredFromEveryPartition(t *testing.T) {
	pool := partitionedPool(t, "momento_partition_retention")
	short, long := partitionedSite(t, pool, "SITE_SHORT", 2), partitionedSite(t, pool, "SITE_LONG", 24)
	ctx := t.Context()
	for _, site := range []uuid.UUID{short, long} {
		for _, days := range []string{"-120", "-10", "45"} {
			if _, err := pool.Exec(ctx, `INSERT INTO raw_events(event_id,site_id,event_name,event_timestamp,visitor_id,session_id)
				SELECT gen_random_uuid(),$1,'d'||$2,now()+($2||' days')::interval,'v','s' FROM generate_series(1,500)`, site, days); err != nil {
				t.Fatal(err)
			}
		}
	}
	worker := Worker{DB: pool, RetentionBatchSize: 70}
	if err := worker.ApplyRetention(ctx); err != nil {
		t.Fatal(err)
	}
	var left string
	if err := pool.QueryRow(ctx, `SELECT string_agg(k||'='||n,' ' ORDER BY k) FROM (SELECT s.site_key||' '||event_name AS k,count(*) n FROM raw_events e JOIN sites s ON s.id=e.site_id GROUP BY 1) x`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	want := []string{"SITE_LONG d-10=500", "SITE_LONG d-120=500", "SITE_LONG d45=500", "SITE_SHORT d-10=500", "SITE_SHORT d45=500"}
	for _, item := range want {
		if !strings.Contains(left, item) {
			t.Errorf("missing %s", item)
		}
	}
	if strings.Contains(left, "SITE_SHORT d-120") || t.Failed() {
		t.Fatalf("left: %s", left)
	}
	var removed int
	if err := pool.QueryRow(ctx, `SELECT (removed->>'raw_events')::int FROM retention_runs ORDER BY id DESC LIMIT 1`).Scan(&removed); err != nil || removed != 500 {
		t.Fatalf("the pass reports %d removed, %v", removed, err)
	}
}
