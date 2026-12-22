package database_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hkjang/Momento/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

func partitionDatabase(t *testing.T, name string) (*pgxpool.Pool, uuid.UUID) {
	t.Helper()
	ctx := t.Context()
	pool, err := database.Open(ctx, scratchDatabase(t, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	org, workspace, site := uuid.New(), uuid.New(), uuid.New()
	for _, step := range historicalSeed(org, workspace, uuid.New(), site, uuid.New())[:4] {
		if _, err := pool.Exec(ctx, step.sql, step.args...); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO raw_events(event_id,site_id,event_name,event_timestamp,visitor_id,session_id)
		SELECT gen_random_uuid(),$1,'click',now()-(n||' hours')::interval,'v'||n%50,'s' FROM generate_series(-20,5000) n`, site); err != nil {
		t.Fatal(err)
	}
	return pool, site
}

func text(t *testing.T, pool *pgxpool.Pool, query string, args ...any) string {
	t.Helper()
	var out string
	if err := pool.QueryRow(t.Context(), query, args...).Scan(&out); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return out
}

func quiet(string, ...any) {}

// Everything about raw_events that a reader, a later migration or an
// administrator could notice.
const describeEvents = `SELECT concat_ws(E'\n',
	(SELECT string_agg(attname||' '||format_type(atttypid,atttypmod)||' '||attnotnull||' '||coalesce(pg_get_expr(adbin,adrelid),''),E'\n' ORDER BY attnum)
		FROM pg_attribute LEFT JOIN pg_attrdef ON adrelid=attrelid AND adnum=attnum WHERE attrelid='raw_events'::regclass AND attnum>0),
	(SELECT string_agg(conname||' '||pg_get_constraintdef(oid),E'\n' ORDER BY conname) FROM pg_constraint WHERE conrelid='raw_events'::regclass),
	(SELECT string_agg(pg_get_indexdef(indexrelid),E'\n' ORDER BY indexrelid::regclass::text) FROM pg_index WHERE indrelid='raw_events'::regclass),
	(SELECT relacl::text FROM pg_class WHERE oid='raw_events'::regclass),
	(SELECT relacl::text||coalesce(reloptions::text,'') FROM pg_class WHERE oid='analytics_events'::regclass),
	pg_get_viewdef('analytics_events'::regclass),
	pg_get_serial_sequence('raw_events','id'))`

const digestEvents = `SELECT count(*)||' '||md5(string_agg(e::text,'|' ORDER BY id)) FROM raw_events e`

// Splitting and going back has to leave every event and every object as it was.
func TestPartitioningKeepsEveryEventAndCanBeUndone(t *testing.T) {
	pool, site := partitionDatabase(t, "momento_partition_roundtrip")
	ctx := t.Context()
	role := "momento_reader_" + strings.ReplaceAll(site.String()[:8], "-", "")
	for _, statement := range []string{
		`CREATE ROLE ` + role,
		`GRANT SELECT ON raw_events,analytics_events TO ` + role,
		// A report somebody built on the table and on the view.
		`CREATE VIEW custom_report AS SELECT site_id,count(*) AS n FROM raw_events GROUP BY 1`,
		`CREATE VIEW custom_over_view AS SELECT count(*) AS n FROM analytics_events`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP OWNED BY `+role)
		_, _ = pool.Exec(context.Background(), `DROP ROLE `+role)
	})
	before, rows := text(t, pool, describeEvents), text(t, pool, digestEvents)
	file := text(t, pool, `SELECT pg_relation_filenode('raw_events')::text`)

	if err := database.PartitionEvents(ctx, pool, quiet); err != nil {
		t.Fatal(err)
	}
	if got := text(t, pool, digestEvents); got != rows {
		t.Fatalf("the events changed: %s, was %s", got, rows)
	}
	if got := text(t, pool, `SELECT pg_relation_filenode('raw_events_history')::text`); got != file {
		t.Fatal("the existing events were rewritten instead of being attached")
	}
	if got := text(t, pool, `SELECT n::text FROM custom_report`) + text(t, pool, `SELECT n::text FROM custom_over_view`); got != "50215021" {
		t.Fatalf("views built on the table do not read the partitioned one: %s", got)
	}
	if text(t, pool, `SELECT (has_table_privilege($1,'raw_events','SELECT') AND has_table_privilege($1,'analytics_events','SELECT'))::text`, role) != "true" {
		t.Fatal("a reader lost access to the events")
	}
	if err := database.PartitionEvents(ctx, pool, quiet); err == nil {
		t.Fatal("an already partitioned table was partitioned again")
	}

	// Events of the months to come land in their own tables and are read back.
	if _, err := pool.Exec(ctx, `INSERT INTO raw_events(event_id,site_id,event_name,event_timestamp,visitor_id,session_id)
		SELECT gen_random_uuid(),$1,'later',now()+(n||' days')::interval,'v','s' FROM generate_series(35,95,5) n`, site); err != nil {
		t.Fatal(err)
	}
	if got := text(t, pool, `SELECT (count(DISTINCT tableoid)>1)::text FROM raw_events WHERE event_name='later'`); got != "true" {
		t.Fatal("later events all went to one table")
	}
	rows = text(t, pool, digestEvents)

	if err := database.RevertPartitions(ctx, pool, false, quiet); err != nil {
		t.Fatal(err)
	}
	if got := text(t, pool, digestEvents); got != rows {
		t.Fatalf("going back changed the events: %s, was %s", got, rows)
	}
	if got := text(t, pool, describeEvents); got != before {
		t.Fatalf("going back left the table different.\nbefore:\n%s\nafter:\n%s", before, got)
	}
	if left := text(t, pool, `SELECT coalesce(string_agg(relname,','),'') FROM pg_class WHERE relname LIKE 'raw_events_%' AND relkind IN ('r','p')`); left != "" {
		t.Fatalf("left behind: %s", left)
	}
	// And it can be done again.
	if err := database.PartitionEvents(ctx, pool, quiet); err == nil {
		t.Fatal("events dated after the boundary were accepted into the history")
	}
	if _, err := pool.Exec(ctx, `DELETE FROM raw_events WHERE event_name='later'`); err != nil {
		t.Fatal(err)
	}
	if err := database.PartitionEvents(ctx, pool, quiet); err != nil {
		t.Fatal(err)
	}
}

// A conversion that cannot finish must leave a table that goes on accepting
// events, including after the boundary it was preparing for.
func TestAFailedConversionLeavesNothingBehind(t *testing.T) {
	pool, site := partitionDatabase(t, "momento_partition_failed")
	ctx := t.Context()
	insert := func(at string) error {
		_, err := pool.Exec(ctx, `INSERT INTO raw_events(event_id,site_id,event_name,event_timestamp,visitor_id,session_id) VALUES(gen_random_uuid(),$1,'future',now()+$2::interval,'v','s')`, site, at)
		return err
	}
	if err := insert("200 days"); err != nil {
		t.Fatal(err)
	}
	before := text(t, pool, describeEvents)
	if err := database.PartitionEvents(ctx, pool, quiet); err == nil || !strings.Contains(err.Error(), "after the boundary") {
		t.Fatalf("got %v", err)
	}
	if got := text(t, pool, describeEvents); got != before {
		t.Fatalf("the table is different after a failure:\n%s", got)
	}

	// Interrupted by the operator, in the middle.
	if _, err := pool.Exec(ctx, `DELETE FROM raw_events WHERE event_name='future'`); err != nil {
		t.Fatal(err)
	}
	interrupted, interrupt := context.WithCancel(ctx)
	if err := database.PartitionEvents(interrupted, pool, func(format string, _ ...any) {
		if strings.HasPrefix(format, "switching") {
			interrupt()
		}
	}); err == nil {
		t.Fatal("an interrupted conversion reported success")
	}
	if got := text(t, pool, describeEvents); got != before {
		t.Fatalf("the table is different after an interruption:\n%s", got)
	}

	// Killed half way, the check is still there. The service clears it.
	if _, err := pool.Exec(ctx, `ALTER TABLE raw_events ADD CONSTRAINT raw_events_partition_boundary CHECK (event_timestamp < now()+interval '1 day') NOT VALID`); err == nil {
		if insert("200 days") == nil {
			t.Fatal("the leftover does not refuse anything, so this proves nothing")
		}
	} else {
		t.Fatal(err)
	}
	if _, err := database.MaintainEventPartitions(ctx, pool, 13); err != nil {
		t.Fatal(err)
	}
	if err := insert("201 days"); err != nil {
		t.Fatalf("the service left the check in place: %v", err)
	}

	// Things the conversion does not know how to carry are refused by name.
	for _, statement := range []string{
		`CREATE FUNCTION own_trigger() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'`,
		`CREATE TRIGGER own_audit AFTER INSERT ON raw_events FOR EACH ROW EXECUTE FUNCTION own_trigger()`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if err := database.PartitionEvents(ctx, pool, quiet); err == nil || !strings.Contains(err.Error(), "own_audit") {
		t.Fatalf("got %v", err)
	}
}

// A long report must not make the conversion hold up everybody behind it.
func TestConversionGivesWayToAReportThatIsReading(t *testing.T) {
	pool, _ := partitionDatabase(t, "momento_partition_busy")
	ctx := t.Context()
	reader, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Rollback(context.Background())
	if _, err := reader.Exec(ctx, `SELECT count(*) FROM raw_events`); err != nil {
		t.Fatal(err)
	}
	waited := make(chan struct{}, 32)
	done := make(chan error, 1)
	go func() {
		done <- database.PartitionEvents(ctx, pool, func(format string, _ ...any) {
			if strings.Contains(format, "in use") {
				waited <- struct{}{}
			}
		})
	}()
	select {
	case <-waited:
	case err := <-done:
		t.Fatalf("finished while the table was being read: %v", err)
	case <-time.After(20 * time.Second):
		t.Fatal("never gave way")
	}
	// Between attempts the table is free for everybody else.
	started := time.Now()
	if _, err := pool.Exec(ctx, `SELECT count(*) FROM raw_events`); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(started); took > 4*time.Second {
		t.Fatalf("another reader waited %s", took)
	}
	if err := reader.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestPartitionsAreCreatedAheadAndDroppedWhenExpired(t *testing.T) {
	pool, site := partitionDatabase(t, "momento_partition_upkeep")
	ctx := t.Context()
	if err := database.PartitionEvents(ctx, pool, quiet); err != nil {
		t.Fatal(err)
	}
	// The service was off: the last months are missing and their events went to
	// the default partition.
	leaves, err := database.EventLeaves(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	months := 0
	for _, leaf := range leaves {
		if leaf.From != nil && leaf.To != nil {
			months++
			if _, err := pool.Exec(ctx, `DROP TABLE `+leaf.Name); err != nil {
				t.Fatal(err)
			}
		}
	}
	if months < 3 {
		t.Fatalf("only %d months were prepared", months)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO raw_events(event_id,site_id,event_name,event_timestamp,visitor_id,session_id)
		SELECT gen_random_uuid(),$1,'late',(SELECT max(e.event_timestamp) FROM raw_events e)+interval '35 days'+(n||' hours')::interval,'v','s' FROM generate_series(1,100) n`, site); err != nil {
		t.Fatal(err)
	}
	if got := text(t, pool, `SELECT count(*)::text FROM raw_events_default`); got != "100" {
		t.Fatalf("%s events in the default partition", got)
	}
	digest := text(t, pool, digestEvents)
	if _, err := database.MaintainEventPartitions(ctx, pool, 13); err != nil {
		t.Fatal(err)
	}
	if got := text(t, pool, digestEvents); got != digest {
		t.Fatal("events were lost while the missing months were created")
	}
	if got := text(t, pool, `SELECT count(*)::text FROM raw_events_default`); got != "0" {
		t.Fatalf("%s events stayed in the default partition", got)
	}

	// An expired month: attach one from two years ago and let retention find it.
	past := time.Now().UTC().AddDate(-2, 0, 0)
	month := time.Date(past.Year(), past.Month(), 1, 0, 0, 0, 0, time.UTC)
	for _, statement := range []string{
		`ALTER TABLE raw_events DETACH PARTITION raw_events_history`,
		fmt.Sprintf(`CREATE TABLE raw_events_old PARTITION OF raw_events FOR VALUES FROM (MINVALUE) TO ('%s')`, month.Format("2006-01-02")),
		fmt.Sprintf(`INSERT INTO raw_events(event_id,site_id,event_name,event_timestamp,visitor_id,session_id) SELECT gen_random_uuid(),'%s','old','%s'::timestamptz-(n||' minutes')::interval,'v','s' FROM generate_series(1,40) n`, site, month.Format("2006-01-02")),
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if removed, err := database.MaintainEventPartitions(ctx, pool, 60); err != nil || removed != 0 {
		t.Fatalf("a site still keeps these events: removed %d, %v", removed, err)
	}
	removed, err := database.MaintainEventPartitions(ctx, pool, 13)
	if err != nil || removed != 40 {
		t.Fatalf("removed %d, %v", removed, err)
	}
	if text(t, pool, `SELECT (to_regclass('raw_events_old') IS NULL)::text`) != "true" {
		t.Fatal("the expired month is still there")
	}
}

// The statement every release up to v0.34.70 expires events with. A ctid names a
// row in each partition, so on a partitioned table it takes events of other
// months with it. An older image has to be stopped before it does.
func TestAnOlderReleaseCannotDeleteFromPartitions(t *testing.T) {
	pool, site := partitionDatabase(t, "momento_partition_downgrade")
	ctx := t.Context()
	if err := database.PartitionEvents(ctx, pool, quiet); err != nil {
		t.Fatal(err)
	}
	before := text(t, pool, digestEvents)
	_, err := pool.Exec(ctx, `DELETE FROM raw_events WHERE ctid = ANY(ARRAY(SELECT ctid FROM raw_events WHERE event_timestamp < now()-make_interval(months=>$1) LIMIT 100))`, 1)
	if err == nil || !strings.Contains(err.Error(), "partitioned") {
		t.Fatalf("got %v", err)
	}
	if got := text(t, pool, digestEvents); got != before {
		t.Fatal("events were deleted")
	}
	// An ordinary deletion, and a site's own, are nobody's mistake.
	if _, err := pool.Exec(ctx, `DELETE FROM raw_events WHERE site_id=$1 AND visitor_id='v1'`, site); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM sites WHERE id=$1`, site); err != nil {
		t.Fatal(err)
	}
	if got := text(t, pool, `SELECT count(*)::text FROM raw_events`); got != "0" {
		t.Fatalf("%s events outlived their site", got)
	}
}
