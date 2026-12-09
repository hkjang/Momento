package service

import (
	"context"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// qualityKey names one data_quality_daily row.
type qualityKey struct {
	siteID      uuid.UUID
	date        string
	environment string
	eventName   string
}

// qualityCounts is what one batch adds to one data_quality_daily row.
type qualityCounts struct {
	accepted, duplicates, late, missingUser, refusedUser, missingFeature, unknownNetwork int64
	piiBlocked, piiDetected, cardinalityViolations                                       int64
}

// qualityTally holds the data_quality_daily increments of a worker batch until
// the batch is about to commit.
//
// The worker used to upsert the counter row once per event, which made every
// batch hold the row lock on (site, today, environment, page_view) from its
// first page view until its commit — the whole batch. The collector increments
// the same row when it accepts a request, so every collect call for that event
// waited for the worker's batch to finish: ingestion latency grew with the size
// of the backlog it was supposed to drain. Counting in memory and writing each
// row once at the end leaves the lock held only for the commit.
//
// A job's counts are kept apart until the job succeeds and then merged, so a job
// rolled back to its savepoint contributes nothing, exactly as before.
type qualityTally map[qualityKey]*qualityCounts

func (t qualityTally) row(siteID uuid.UUID, date, environment, eventName string) *qualityCounts {
	key := qualityKey{siteID: siteID, date: date, environment: environment, eventName: eventName}
	counts := t[key]
	if counts == nil {
		counts = &qualityCounts{}
		t[key] = counts
	}
	return counts
}

func (t qualityTally) merge(other qualityTally) {
	for key, add := range other {
		counts := t.row(key.siteID, key.date, key.environment, key.eventName)
		counts.accepted += add.accepted
		counts.duplicates += add.duplicates
		counts.late += add.late
		counts.missingUser += add.missingUser
		counts.refusedUser += add.refusedUser
		counts.missingFeature += add.missingFeature
		counts.unknownNetwork += add.unknownNetwork
		counts.piiBlocked += add.piiBlocked
		counts.piiDetected += add.piiDetected
		counts.cardinalityViolations += add.cardinalityViolations
	}
}

// flush writes every row in a fixed order, so two workers flushing overlapping
// rows lock them in the same order and cannot deadlock.
func (t qualityTally) flush(ctx context.Context, tx pgx.Tx) error {
	keys := make([]qualityKey, 0, len(t))
	for key := range t {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.siteID != b.siteID {
			return a.siteID.String() < b.siteID.String()
		}
		if a.date != b.date {
			return a.date < b.date
		}
		if a.environment != b.environment {
			return a.environment < b.environment
		}
		return a.eventName < b.eventName
	})
	for _, key := range keys {
		c := t[key]
		if _, err := tx.Exec(ctx, `INSERT INTO data_quality_daily(site_id,event_date,environment,event_name,accepted,duplicates,late_events,missing_user_id,refused_user_id,missing_feature,unknown_network,pii_blocked,pii_detected,cardinality_violations)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
			ON CONFLICT(site_id,event_date,environment,event_name) DO UPDATE SET
			accepted=data_quality_daily.accepted+excluded.accepted,
			duplicates=data_quality_daily.duplicates+excluded.duplicates,
			late_events=data_quality_daily.late_events+excluded.late_events,
			missing_user_id=data_quality_daily.missing_user_id+excluded.missing_user_id,
			refused_user_id=data_quality_daily.refused_user_id+excluded.refused_user_id,
			missing_feature=data_quality_daily.missing_feature+excluded.missing_feature,
			unknown_network=data_quality_daily.unknown_network+excluded.unknown_network,
			pii_blocked=data_quality_daily.pii_blocked+excluded.pii_blocked,
			pii_detected=data_quality_daily.pii_detected+excluded.pii_detected,
			cardinality_violations=data_quality_daily.cardinality_violations+excluded.cardinality_violations,
			updated_at=now()`,
			key.siteID, key.date, key.environment, key.eventName,
			c.accepted, c.duplicates, c.late, c.missingUser, c.refusedUser, c.missingFeature, c.unknownNetwork, c.piiBlocked, c.piiDetected, c.cardinalityViolations); err != nil {
			return err
		}
	}
	return nil
}

// dimensionKey names one data_quality_dimension_values row.
type dimensionKey struct {
	siteID                             uuid.UUID
	date, environment, dimension, hash string
}

// batchState is what a worker batch remembers across its jobs. Everything in it
// was written by a job that succeeded, so it is true of the transaction.
type batchState struct {
	conversions map[conversionKey]bool
	dimensions  map[dimensionKey]bool
}

// jobState is what one inbox job adds. It is merged into the batch only when
// the job succeeds; a job rolled back to its savepoint leaves nothing behind.
type jobState struct {
	tally      qualityTally
	dimensions map[dimensionKey]bool
}

// execer is the one method the summary upserts need, so they can either run at
// once on the transaction or be queued on a pipeline.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// pipeline queues statements and sends them to the database in one round trip.
type pipeline struct{ batch pgx.Batch }

func (p *pipeline) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	p.batch.Queue(sql, args...)
	return pgconn.CommandTag{}, nil
}

// send runs the queued statements in order on tx and returns the first error.
func (p *pipeline) send(ctx context.Context, tx pgx.Tx) error {
	if p.batch.Len() == 0 {
		return nil
	}
	results := tx.SendBatch(ctx, &p.batch)
	for index := 0; index < p.batch.Len(); index++ {
		if _, err := results.Exec(); err != nil {
			_ = results.Close()
			return err
		}
	}
	return results.Close()
}
