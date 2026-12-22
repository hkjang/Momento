package database

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// raw_events can be kept in one table or split by month. Splitting is an
// operator's decision, taken with the `momento partition` command, and never
// happens as part of an upgrade.
//
// Nothing is copied. The table there is becomes the first partition as it stands,
// holding everything up to a boundary in the near future, and the months after
// that get tables of their own. The history empties as retention passes over it
// and is dropped when its last month expires.
//
// PostgreSQL cannot keep UNIQUE(site_id,event_id) across partitions, because a
// unique index there has to include the month. Each partition keeps its own, and
// the worker looks for the event in all of them before it inserts, one batch at a
// time (LockIngest).
const (
	eventsTable    = "raw_events"
	historyTable   = "raw_events_history"
	defaultTable   = "raw_events_default"
	retiredTable   = "raw_events_retired"
	boundaryCheck  = "raw_events_partition_boundary"
	historySuffix  = "_history"
	guardFunction  = "momento_refuse_ctid_delete"
	monthsAhead    = 3
	boundaryMargin = 72 * time.Hour

	// ingestLock is held by every worker batch: shared while the table is whole,
	// alone once it is split.
	ingestLock = 0x6d6f6d656e7470
	// partitionLock keeps two conversions, or a conversion and the hourly
	// upkeep, apart.
	partitionLock = 0x6d6f6d656e7471
)

// RevertRowLimit is how many events may have to be moved back before a revert
// asks to be forced. They are moved while the table is locked.
const RevertRowLimit = 2_000_000

type execer interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// EventLeaf is one table that holds events.
type EventLeaf struct {
	Name string
	// From and To are nil where the partition is open on that side.
	From, To *time.Time
	Default  bool
	Rows     int64
	Bytes    int64
}

// PartitionStatus describes how raw_events is stored.
type PartitionStatus struct {
	Partitioned bool
	Leaves      []EventLeaf
	// Boundary is where the history would end if the table were split now.
	Boundary time.Time
	// Problems are reasons not to split it. Warnings are worth knowing first.
	Problems []string
	Warnings []string
}

// LockIngest is taken at the start of a worker batch. When the table is split,
// batches run one at a time, so that looking for an event and inserting it cannot
// be separated by another instance inserting the same one into another month.
func LockIngest(ctx context.Context, tx execer) error {
	_, err := tx.Exec(ctx, `SELECT CASE WHEN (SELECT relkind FROM pg_class WHERE oid=to_regclass('raw_events'))='p'
		THEN pg_advisory_xact_lock($1) ELSE pg_advisory_xact_lock_shared($1) END`, int64(ingestLock))
	return err
}

// EventLeaves lists the tables that hold events: raw_events itself, or its
// partitions. Anything that addresses rows by ctid has to go through it, because
// a ctid names a different row in every partition.
func EventLeaves(ctx context.Context, db execer) ([]EventLeaf, error) {
	rows, err := db.Query(ctx, `
		WITH leaf AS (
			SELECT c.oid,c.relname,c.reltuples,pg_get_expr(c.relpartbound,c.oid) AS bound
			FROM pg_inherits i JOIN pg_class c ON c.oid=i.inhrelid WHERE i.inhparent=to_regclass('raw_events')
			UNION ALL
			SELECT oid,relname,reltuples,NULL FROM pg_class WHERE oid=to_regclass('raw_events') AND relkind='r'
		)
		SELECT relname,coalesce(bound='DEFAULT',false),
			substring(bound FROM $re$FROM \('([^']+)'\)$re$)::timestamptz,
			substring(bound FROM $re$TO \('([^']+)'\)$re$)::timestamptz,
			greatest(reltuples,0)::bigint,pg_total_relation_size(oid)
		FROM leaf ORDER BY 2,4 NULLS LAST,1`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (EventLeaf, error) {
		var leaf EventLeaf
		err := row.Scan(&leaf.Name, &leaf.Default, &leaf.From, &leaf.To, &leaf.Rows, &leaf.Bytes)
		return leaf, err
	})
}

func partitioned(ctx context.Context, db execer) (bool, error) {
	var kind *string
	err := db.QueryRow(ctx, `SELECT (SELECT relkind::text FROM pg_class WHERE oid=to_regclass('raw_events'))`).Scan(&kind)
	if err == nil && kind == nil {
		err = errors.New("raw_events does not exist")
	}
	return err == nil && *kind == "p", err
}

func monthStart(at time.Time) time.Time {
	at = at.UTC()
	return time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// nextBoundary is the first month that no event can already belong to. The
// collector takes timestamps up to a day ahead, and between checking the table
// and splitting it there has to be time to spare.
func nextBoundary(now time.Time) time.Time {
	return monthStart(now.Add(boundaryMargin)).AddDate(0, 1, 0)
}

func leafName(month time.Time) string {
	return fmt.Sprintf("%s_y%04dm%02d", eventsTable, month.Year(), int(month.Month()))
}

func quote(name string) string { return pgx.Identifier{name}.Sanitize() }

func instant(at time.Time) string { return "'" + at.UTC().Format("2006-01-02 15:04:05+00") + "'" }

// EventPartitions reports how the events are stored and what stands in the way of
// splitting them. It changes nothing.
func EventPartitions(ctx context.Context, pool *pgxpool.Pool) (PartitionStatus, error) {
	var status PartitionStatus
	var err error
	if status.Partitioned, err = partitioned(ctx, pool); err != nil {
		return status, err
	}
	if status.Leaves, err = EventLeaves(ctx, pool); err != nil {
		return status, err
	}
	var now time.Time
	var locks int
	if err := pool.QueryRow(ctx, `SELECT now(),current_setting('max_locks_per_transaction')::int`).Scan(&now, &locks); err != nil {
		return status, err
	}
	if locks < 128 {
		status.Warnings = append(status.Warnings, fmt.Sprintf("max_locks_per_transaction is %d; a query over the whole history locks every partition and its indexes, so 256 is recommended (takes a PostgreSQL restart)", locks))
	}
	if status.Partitioned {
		for _, leaf := range status.Leaves {
			if !leaf.Default {
				continue
			}
			var used bool
			if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM raw_events_default)`).Scan(&used); err != nil {
				return status, err
			}
			if used {
				status.Warnings = append(status.Warnings, "raw_events_default holds events: either their month had no partition when they arrived or it has already been dropped by retention. They are read and expired like any other")
			}
		}
		return status, nil
	}
	status.Boundary = nextBoundary(now)
	status.Problems, err = partitionProblems(ctx, pool, status.Boundary)
	return status, err
}

// partitionProblems finds what this conversion does not know how to carry over.
// An installation that has grown triggers or replication on the table is refused
// rather than converted without them.
func partitionProblems(ctx context.Context, db execer, boundary time.Time) ([]string, error) {
	versions, err := Versions()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `
		SELECT 'PostgreSQL 13 or later is required' WHERE current_setting('server_version_num')::int<130000
		UNION ALL SELECT 'the database is not at the version of this program; start the service with this image first'
			WHERE NOT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1) OR (SELECT count(*) FROM schema_migrations)<>$2
		UNION ALL SELECT 'the connected role does not own raw_events' FROM pg_class WHERE oid=to_regclass('raw_events') AND NOT pg_has_role(relowner,'USAGE')
		UNION ALL SELECT 'trigger '||tgname||' is defined on raw_events' FROM pg_trigger WHERE tgrelid=to_regclass('raw_events') AND NOT tgisinternal
		UNION ALL SELECT 'row level security is enabled on raw_events' FROM pg_class WHERE oid=to_regclass('raw_events') AND relrowsecurity
		UNION ALL SELECT 'raw_events is published for logical replication' FROM pg_publication_rel WHERE prrelid=to_regclass('raw_events')
		UNION ALL SELECT 'raw_events takes part in table inheritance' FROM pg_inherits WHERE inhparent=to_regclass('raw_events') OR inhrelid=to_regclass('raw_events')
		UNION ALL SELECT 'column privileges are granted on raw_events.'||attname FROM pg_attribute WHERE attrelid=to_regclass('raw_events') AND attacl IS NOT NULL
		UNION ALL SELECT 'index '||indexrelid::regclass||' is not valid; rebuild or drop it' FROM pg_index WHERE indrelid=to_regclass('raw_events') AND NOT indisvalid
		UNION ALL SELECT 'table '||conrelid::regclass||' has a foreign key to raw_events' FROM pg_constraint WHERE confrelid=to_regclass('raw_events') AND contype='f'
		UNION ALL SELECT DISTINCT 'materialized view '||r.ev_class::regclass||' reads raw_events directly' FROM pg_depend d JOIN pg_rewrite r ON r.oid=d.objid JOIN pg_class c ON c.oid=r.ev_class
			WHERE d.classid='pg_rewrite'::regclass AND d.refobjid=to_regclass('raw_events') AND c.relkind='m'
		UNION ALL SELECT 'a table named '||n||' already exists' FROM unnest($3::text[]) n WHERE to_regclass(n) IS NOT NULL`,
		versions[len(versions)-1], len(versions), []string{historyTable, defaultTable, retiredTable, leafName(boundary)})
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// Progress receives one line for each step of a conversion.
type Progress func(format string, args ...any)

// exclusively runs work on a connection that holds the partition lock.
func exclusively(ctx context.Context, pool *pgxpool.Pool, work func(*pgxpool.Conn) error) (bool, error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Release()
	var held bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, int64(partitionLock)).Scan(&held); err != nil || !held {
		return false, err
	}
	defer func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, int64(partitionLock))
	}()
	return true, work(conn)
}

// briefly runs a transaction that needs locks nobody may wait behind for long. A
// report that is still reading makes it give up after a moment and try again,
// instead of holding up everything that arrives after it.
func briefly(ctx context.Context, conn *pgxpool.Conn, attempts int, say Progress, work func(pgx.Tx) error) error {
	for attempt := 1; ; attempt++ {
		err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout='3s'`); err != nil {
				return err
			}
			return work(tx)
		})
		var refused *pgconn.PgError
		busy := errors.As(err, &refused) && (refused.Code == "55P03" || refused.Code == "40P01")
		if !busy || attempt >= attempts {
			return err
		}
		say("raw_events is in use; trying again (%d/%d)", attempt, attempts)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}

func dropBoundaryCheck(ctx context.Context, conn *pgxpool.Conn, attempts int, say Progress) error {
	return briefly(ctx, conn, attempts, say, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `ALTER TABLE raw_events DROP CONSTRAINT IF EXISTS `+boundaryCheck)
		return err
	})
}

// PartitionEvents splits raw_events by month. Collection and reports go on while
// the existing rows are checked, which is the part that takes time; the change
// itself is one short transaction that either happens whole or not at all.
func PartitionEvents(ctx context.Context, pool *pgxpool.Pool, say Progress) error {
	held, err := exclusively(ctx, pool, func(conn *pgxpool.Conn) (err error) {
		already, err := partitioned(ctx, conn)
		if err != nil {
			return err
		}
		if already {
			return errors.New("raw_events is already partitioned")
		}
		var now time.Time
		if err := conn.QueryRow(ctx, `SELECT now()`).Scan(&now); err != nil {
			return err
		}
		boundary := nextBoundary(now)
		problems, err := partitionProblems(ctx, conn, boundary)
		if err != nil {
			return err
		}
		if len(problems) > 0 {
			return fmt.Errorf("raw_events cannot be partitioned: %s", strings.Join(problems, "; "))
		}

		// With this constraint proven beforehand, attaching the table does not
		// read it again under the lock. Left behind, it would refuse every event
		// from the boundary on, so it goes away whatever happens next; if this
		// process is killed, the service removes it (MaintainEventPartitions).
		say("checking that every event is before %s; collection and reports continue", boundary.Format("2006-01-02"))
		if err := dropBoundaryCheck(ctx, conn, 10, say); err != nil {
			return err
		}
		defer func() {
			if err != nil {
				// On a connection of its own: an operator who interrupts this
				// takes the first one with them.
				after := context.WithoutCancel(ctx)
				fresh, cleanup := pool.Acquire(after)
				if cleanup == nil {
					cleanup = dropBoundaryCheck(after, fresh, 10, say)
					fresh.Release()
				}
				if cleanup != nil {
					err = fmt.Errorf("%w; constraint %s is still on raw_events and the running service will remove it: %v", err, boundaryCheck, cleanup)
				}
			}
		}()
		if err := briefly(ctx, conn, 10, say, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `ALTER TABLE raw_events ADD CONSTRAINT `+boundaryCheck+` CHECK (event_timestamp < `+instant(boundary)+`) NOT VALID`)
			return err
		}); err != nil {
			return err
		}
		if _, err := conn.Exec(ctx, `ALTER TABLE raw_events VALIDATE CONSTRAINT `+boundaryCheck); err != nil {
			return fmt.Errorf("raw_events holds events dated after the boundary: %w", err)
		}
		say("switching to monthly partitions")
		started := time.Now()
		if err := briefly(ctx, conn, 20, say, func(tx pgx.Tx) error {
			started = time.Now()
			return splitEvents(ctx, tx, boundary)
		}); err != nil {
			return err
		}
		say("switched in %s", time.Since(started).Round(time.Millisecond))
		// The planner knows nothing about the new parent until this has run, and
		// autovacuum never does it for a partitioned table.
		if _, analyzeErr := conn.Exec(ctx, `ANALYZE raw_events`); analyzeErr != nil {
			say("statistics could not be refreshed; run ANALYZE raw_events later: %v", analyzeErr)
		}
		return nil
	})
	if err == nil && !held {
		return errors.New("another partition operation is running")
	}
	return err
}

type tableParts struct {
	indexes     []namedSQL
	uniques     []string
	foreignKeys []namedSQL
	views       []string
	grants      []string
	owner       string
	sequence    *string
}

type namedSQL struct{ name, sql string }

func collectPairs(ctx context.Context, tx execer, query string) ([]namedSQL, error) {
	rows, err := tx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (namedSQL, error) {
		var out namedSQL
		err := row.Scan(&out.name, &out.sql)
		return out, err
	})
}

func collectText(ctx context.Context, tx execer, query string) ([]string, error) {
	rows, err := tx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// readParts takes down everything that refers to raw_events by identity rather
// than by name, as statements that will find whichever table has the name when
// they are run.
func readParts(ctx context.Context, tx execer) (tableParts, error) {
	var parts tableParts
	var err error
	if parts.indexes, err = collectPairs(ctx, tx, `SELECT c.relname,pg_get_indexdef(i.indexrelid) FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid
		WHERE i.indrelid='raw_events'::regclass AND NOT i.indisunique ORDER BY 1`); err != nil {
		return parts, err
	}
	if parts.uniques, err = collectText(ctx, tx, `SELECT c.relname FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid
		WHERE i.indrelid='raw_events'::regclass AND i.indisunique ORDER BY 1`); err != nil {
		return parts, err
	}
	if parts.foreignKeys, err = collectPairs(ctx, tx, `SELECT conname,pg_get_constraintdef(oid) FROM pg_constraint
		WHERE conrelid='raw_events'::regclass AND contype='f' ORDER BY 1`); err != nil {
		return parts, err
	}
	// Replaced in place, so the views keep their own privileges and whatever is
	// built on top of them.
	if parts.views, err = collectText(ctx, tx, `SELECT DISTINCT 'CREATE OR REPLACE VIEW '||c.oid::regclass||
			CASE WHEN c.reloptions IS NULL THEN '' ELSE ' WITH ('||array_to_string(c.reloptions,',')||')' END||' AS '||pg_get_viewdef(c.oid)
		FROM pg_depend d JOIN pg_rewrite r ON r.oid=d.objid JOIN pg_class c ON c.oid=r.ev_class
		WHERE d.classid='pg_rewrite'::regclass AND d.refclassid='pg_class'::regclass AND d.refobjid='raw_events'::regclass AND c.relkind='v'`); err != nil {
		return parts, err
	}
	if parts.grants, err = collectText(ctx, tx, `SELECT format('GRANT %s ON raw_events TO %s%s',a.privilege_type,
			CASE WHEN a.grantee=0 THEN 'PUBLIC' ELSE quote_ident(pg_get_userbyid(a.grantee)) END,CASE WHEN a.is_grantable THEN ' WITH GRANT OPTION' ELSE '' END)
		FROM pg_class c, aclexplode(c.relacl) a WHERE c.oid='raw_events'::regclass AND a.grantee<>c.relowner`); err != nil {
		return parts, err
	}
	err = tx.QueryRow(ctx, `SELECT quote_ident(pg_get_userbyid(relowner)),pg_get_serial_sequence('raw_events','id') FROM pg_class WHERE oid='raw_events'::regclass`).Scan(&parts.owner, &parts.sequence)
	return parts, err
}

func run(ctx context.Context, tx execer, statements ...string) error {
	for _, statement := range statements {
		if _, err := tx.Exec(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", strings.SplitN(statement, "\n", 2)[0], err)
		}
	}
	return nil
}

// lockEvents stops the worker first and the readers second, so that nobody is
// kept waiting for a batch that is still running. The views come before the
// table, because that is the order a report takes them in: the other way round,
// one that had just opened the view and this waited for each other, and
// PostgreSQL ended the report.
func lockEvents(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(ingestLock)); err != nil {
		return err
	}
	views, err := collectText(ctx, tx, `SELECT DISTINCT c.oid::regclass::text FROM pg_depend d JOIN pg_rewrite r ON r.oid=d.objid JOIN pg_class c ON c.oid=r.ev_class
		WHERE d.classid='pg_rewrite'::regclass AND d.refclassid='pg_class'::regclass AND d.refobjid='raw_events'::regclass AND c.relkind='v' ORDER BY 1`)
	if err != nil {
		return err
	}
	for _, view := range views {
		if err := run(ctx, tx, `LOCK TABLE `+view+` IN ACCESS EXCLUSIVE MODE`); err != nil {
			return err
		}
	}
	return run(ctx, tx, `LOCK TABLE raw_events IN ACCESS EXCLUSIVE MODE`)
}

func splitEvents(ctx context.Context, tx pgx.Tx, boundary time.Time) error {
	if err := lockEvents(ctx, tx); err != nil {
		return err
	}
	var now time.Time
	var historyID, historyFile, historyIndexes int64
	if err := tx.QueryRow(ctx, `SELECT clock_timestamp(),c.oid::bigint,pg_relation_filenode(c.oid)::bigint,(SELECT count(*) FROM pg_index WHERE indrelid=c.oid) FROM pg_class c WHERE c.oid='raw_events'::regclass`).
		Scan(&now, &historyID, &historyFile, &historyIndexes); err != nil {
		return err
	}
	if now.Add(25 * time.Hour).After(boundary) {
		return fmt.Errorf("the check took until just before %s; run the command again", boundary.Format("2006-01-02"))
	}
	parts, err := readParts(ctx, tx)
	if err != nil {
		return err
	}

	statements := []string{`ALTER TABLE raw_events RENAME TO ` + historyTable}
	for _, index := range parts.indexes {
		statements = append(statements, `ALTER INDEX `+quote(index.name)+` RENAME TO `+quote(index.name+historySuffix))
	}
	for _, name := range parts.uniques {
		statements = append(statements, `ALTER INDEX `+quote(name)+` RENAME TO `+quote(name+historySuffix))
	}
	statements = append(statements,
		`CREATE TABLE raw_events (LIKE `+historyTable+` INCLUDING DEFAULTS INCLUDING CONSTRAINTS INCLUDING GENERATED INCLUDING STORAGE INCLUDING COMMENTS) PARTITION BY RANGE (event_timestamp)`,
		`ALTER TABLE raw_events DROP CONSTRAINT `+boundaryCheck,
		`ALTER TABLE raw_events OWNER TO `+parts.owner,
	)
	if parts.sequence != nil {
		// It belongs to the column of the old table, and would be dropped with it
		// on the day the history expires.
		statements = append(statements, `ALTER SEQUENCE `+*parts.sequence+` OWNED BY raw_events.id`)
	}
	for _, key := range parts.foreignKeys {
		statements = append(statements, `ALTER TABLE raw_events ADD CONSTRAINT `+quote(key.name)+` `+key.sql)
	}
	for _, index := range parts.indexes {
		statements = append(statements, index.sql)
	}
	statements = append(statements,
		`ALTER TABLE raw_events ATTACH PARTITION `+historyTable+` FOR VALUES FROM (MINVALUE) TO (`+instant(boundary)+`)`,
		`ALTER TABLE `+historyTable+` DROP CONSTRAINT `+boundaryCheck,
	)
	statements = append(statements, parts.grants...)
	statements = append(statements, parts.views...)
	// Releases before this one delete expired events by ctid through raw_events.
	// On a partitioned table that removes rows from other months, so an older
	// image started against this database has to fail instead.
	statements = append(statements, `CREATE OR REPLACE FUNCTION `+guardFunction+`() RETURNS trigger LANGUAGE plpgsql AS $fn$
BEGIN
  IF current_query() ~* '\mctid\M' THEN
    RAISE EXCEPTION 'raw_events is partitioned: deleting by ctid through it would remove unrelated events'
      USING HINT = 'This release of Momento does not support partitioned events. Run a newer one, or `+"`momento partition revert`"+` first.';
  END IF;
  RETURN NULL;
END $fn$`,
		`CREATE TRIGGER `+guardFunction+` BEFORE DELETE ON raw_events FOR EACH STATEMENT EXECUTE FUNCTION `+guardFunction+`()`,
	)
	if err := run(ctx, tx, statements...); err != nil {
		return err
	}
	for ahead := 0; ahead < monthsAhead; ahead++ {
		if err := createLeaf(ctx, tx, boundary.AddDate(0, ahead, 0), false); err != nil {
			return err
		}
	}
	if err := run(ctx, tx,
		`CREATE TABLE `+defaultTable+` PARTITION OF raw_events DEFAULT`,
		`ALTER TABLE `+defaultTable+` ADD UNIQUE (site_id,event_id)`); err != nil {
		return err
	}

	// The proof is taken before the commit: the history is the same table in the
	// same file, no index was rebuilt on it, and every index and view of the new
	// raw_events is complete.
	var same, indexesValid, viewsMoved bool
	if err := tx.QueryRow(ctx, `SELECT
		EXISTS(SELECT 1 FROM pg_inherits i JOIN pg_class c ON c.oid=i.inhrelid WHERE i.inhparent='raw_events'::regclass AND c.oid=$1::bigint::oid
			AND pg_relation_filenode(c.oid)::bigint=$2 AND (SELECT count(*) FROM pg_index WHERE indrelid=c.oid)=$3),
		(SELECT count(*)=$4 AND bool_and(indisvalid) FROM pg_index WHERE indrelid='raw_events'::regclass),
		NOT EXISTS(SELECT 1 FROM pg_depend WHERE classid='pg_rewrite'::regclass AND refclassid='pg_class'::regclass AND refobjid=$1::bigint::oid)`,
		historyID, historyFile, historyIndexes, len(parts.indexes)).Scan(&same, &indexesValid, &viewsMoved); err != nil {
		return err
	}
	if !same || !indexesValid || !viewsMoved {
		return fmt.Errorf("the result did not match what was expected and was rolled back (history intact: %t, indexes: %t, views: %t)", same, indexesValid, viewsMoved)
	}
	return nil
}

// createLeaf adds one month. Events of that month that had to go to the default
// partition are moved, because PostgreSQL refuses a partition whose rows are
// already somewhere else.
func createLeaf(ctx context.Context, tx pgx.Tx, month time.Time, hasDefault bool) error {
	name, from, to := leafName(month), instant(month), instant(month.AddDate(0, 1, 0))
	statements := []string{
		`CREATE TABLE ` + name + ` (LIKE raw_events INCLUDING DEFAULTS INCLUDING CONSTRAINTS INCLUDING GENERATED INCLUDING STORAGE)`,
		`ALTER TABLE ` + name + ` ADD UNIQUE (site_id,event_id)`,
	}
	if hasDefault {
		columns, err := eventColumns(ctx, tx)
		if err != nil {
			return err
		}
		statements = append(statements,
			`LOCK TABLE `+defaultTable+` IN ACCESS EXCLUSIVE MODE`,
			`WITH moved AS (DELETE FROM `+defaultTable+` WHERE event_timestamp >= `+from+` AND event_timestamp < `+to+` RETURNING *)
				INSERT INTO `+name+`(`+columns+`) SELECT `+columns+` FROM moved`)
	}
	return run(ctx, tx, append(statements, `ALTER TABLE raw_events ATTACH PARTITION `+name+` FOR VALUES FROM (`+from+`) TO (`+to+`)`)...)
}

func eventColumns(ctx context.Context, tx execer) (string, error) {
	var columns string
	err := tx.QueryRow(ctx, `SELECT string_agg(quote_ident(attname),',' ORDER BY attnum) FROM pg_attribute
		WHERE attrelid='raw_events'::regclass AND attnum>0 AND NOT attisdropped AND attgenerated=''`).Scan(&columns)
	return columns, err
}

// MaintainEventPartitions prepares the months to come and drops the ones that
// have expired for every site. keepMonths is the longest any site keeps its
// events. It reports how many events went with the partitions it dropped, and does
// nothing to a table that is not partitioned beyond clearing up after a
// conversion that was killed.
func MaintainEventPartitions(ctx context.Context, pool *pgxpool.Pool, keepMonths int) (int64, error) {
	var removed int64
	quiet := func(string, ...any) {}
	_, err := exclusively(ctx, pool, func(conn *pgxpool.Conn) error {
		split, err := partitioned(ctx, conn)
		if err != nil {
			return err
		}
		if !split {
			var left bool
			if err := conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='raw_events'::regclass AND conname=$1)`, boundaryCheck).Scan(&left); err != nil || !left {
				return err
			}
			return dropBoundaryCheck(ctx, conn, 3, quiet)
		}
		leaves, err := EventLeaves(ctx, conn)
		if err != nil {
			return err
		}
		var now, cutoff time.Time
		if err := conn.QueryRow(ctx, `SELECT now(),now()-make_interval(months=>$1)`, keepMonths).Scan(&now, &cutoff); err != nil {
			return err
		}
		var failures []error
		var latest time.Time
		hasDefault := false
		for _, leaf := range leaves {
			hasDefault = hasDefault || leaf.Default
			if leaf.To == nil {
				continue
			}
			if leaf.To.After(latest) {
				latest = *leaf.To
			}
			if leaf.To.After(cutoff) {
				continue
			}
			var rows int64
			if err := conn.QueryRow(ctx, `SELECT count(*) FROM `+quote(leaf.Name)).Scan(&rows); err != nil {
				failures = append(failures, err)
				continue
			}
			if err := briefly(ctx, conn, 1, quiet, func(tx pgx.Tx) error { return run(ctx, tx, `DROP TABLE `+quote(leaf.Name)) }); err != nil {
				failures = append(failures, fmt.Errorf("drop expired partition %s: %w", leaf.Name, err))
				continue
			}
			removed += rows
		}
		// From where the last one ends, so that a service that was off for months
		// catches up without leaving a gap.
		month := monthStart(now)
		if latest.After(month) {
			month = latest.UTC()
		}
		created := false
		for until := monthStart(now).AddDate(0, monthsAhead, 0); !month.After(until); month = month.AddDate(0, 1, 0) {
			next := month
			if err := briefly(ctx, conn, 3, quiet, func(tx pgx.Tx) error { return createLeaf(ctx, tx, next, hasDefault) }); err != nil {
				failures = append(failures, fmt.Errorf("create partition %s: %w", leafName(next), err))
				break
			}
			created = true
		}
		if created {
			if _, err := conn.Exec(ctx, `ANALYZE raw_events`); err != nil {
				failures = append(failures, err)
			}
		}
		return errors.Join(failures...)
	})
	return removed, err
}

var trailingHistory = regexp.MustCompile(historySuffix + `$`)

// RevertPartitions puts raw_events back into one table, for going back to a
// release that cannot read partitions. The events recorded since the boundary are
// moved into the history while the table is locked, so it is quick soon after the
// conversion and slower with every month that passes.
func RevertPartitions(ctx context.Context, pool *pgxpool.Pool, force bool, say Progress) error {
	held, err := exclusively(ctx, pool, func(conn *pgxpool.Conn) error {
		split, err := partitioned(ctx, conn)
		if err != nil {
			return err
		}
		if !split {
			return errors.New("raw_events is not partitioned")
		}
		leaves, err := EventLeaves(ctx, conn)
		if err != nil {
			return err
		}
		var history bool
		var moving int64
		for _, leaf := range leaves {
			if leaf.Name == historyTable {
				history = true
				continue
			}
			var rows int64
			if err := conn.QueryRow(ctx, `SELECT count(*) FROM `+quote(leaf.Name)).Scan(&rows); err != nil {
				return err
			}
			moving += rows
		}
		if !history {
			return errors.New("the original table has expired and was dropped, so there is nothing to go back to")
		}
		if moving > RevertRowLimit && !force {
			return fmt.Errorf("%d events would have to be moved while collection and reports wait; use -force to do it anyway", moving)
		}
		say("moving %d events back; collection is queued and reports wait until it is done", moving)
		if err := briefly(ctx, conn, 20, say, func(tx pgx.Tx) error { return mergeEvents(ctx, tx) }); err != nil {
			return err
		}
		if _, analyzeErr := conn.Exec(ctx, `ANALYZE raw_events`); analyzeErr != nil {
			say("statistics could not be refreshed; run ANALYZE raw_events later: %v", analyzeErr)
		}
		return nil
	})
	if err == nil && !held {
		return errors.New("another partition operation is running")
	}
	return err
}

func mergeEvents(ctx context.Context, tx pgx.Tx) error {
	if err := lockEvents(ctx, tx); err != nil {
		return err
	}
	parts, err := readParts(ctx, tx)
	if err != nil {
		return err
	}
	columns, err := eventColumns(ctx, tx)
	if err != nil {
		return err
	}
	// Which index of the history stands for which of raw_events. A release after
	// the conversion may have added some, and those were named by PostgreSQL.
	attached, err := collectPairs(ctx, tx, `SELECT child.relname,parent.relname FROM pg_inherits i
		JOIN pg_class child ON child.oid=i.inhrelid JOIN pg_class parent ON parent.oid=i.inhparent
		JOIN pg_index x ON x.indexrelid=child.oid WHERE x.indrelid='`+historyTable+`'::regclass`)
	if err != nil {
		return err
	}
	uniques, err := collectText(ctx, tx, `SELECT c.relname FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid WHERE i.indrelid='`+historyTable+`'::regclass AND i.indisunique`)
	if err != nil {
		return err
	}
	if err := run(ctx, tx, `ALTER TABLE raw_events DETACH PARTITION `+historyTable); err != nil {
		return err
	}
	var expected int64
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM raw_events`).Scan(&expected); err != nil {
		return err
	}
	moved, err := tx.Exec(ctx, `INSERT INTO `+historyTable+`(`+columns+`) SELECT `+columns+` FROM raw_events`)
	if err != nil {
		return err
	}
	if moved.RowsAffected() != expected {
		return fmt.Errorf("%d of %d events were moved; nothing was changed", moved.RowsAffected(), expected)
	}
	statements := []string{
		`ALTER TABLE raw_events RENAME TO ` + retiredTable,
		`ALTER TABLE ` + historyTable + ` RENAME TO raw_events`,
	}
	if parts.sequence != nil {
		statements = append(statements, `ALTER SEQUENCE `+*parts.sequence+` OWNED BY raw_events.id`)
	}
	statements = append(statements, parts.grants...)
	statements = append(statements, parts.views...)
	statements = append(statements, `DROP TABLE `+retiredTable, `DROP FUNCTION `+guardFunction+`()`)
	for _, pair := range attached {
		statements = append(statements, `ALTER INDEX `+quote(pair.name)+` RENAME TO `+quote(pair.sql))
	}
	for _, name := range uniques {
		if original := trailingHistory.ReplaceAllString(name, ""); original != name {
			statements = append(statements, `ALTER INDEX `+quote(name)+` RENAME TO `+quote(original))
		}
	}
	return run(ctx, tx, statements...)
}
