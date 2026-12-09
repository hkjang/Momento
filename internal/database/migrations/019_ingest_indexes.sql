-- Indexes for the paths that slowed down as history accumulated.
--
-- Identity propagation. When an event carries a user id, the worker points the
-- visitor's rows in four summary tables at the canonical user. visitors and
-- visitor_sessions are keyed by visitor already, but the two daily tables are
-- keyed by date first and had no index that starts with (site_id, visitor_id),
-- so each of those two statements read every daily row of the site — on every
-- identified event. The cost grew with each day of history and with each
-- visitor, which is how inserting became slower the longer a site collected.
CREATE INDEX IF NOT EXISTS daily_site_visitors_site_visitor_idx ON daily_site_visitors(site_id,visitor_id);
CREATE INDEX IF NOT EXISTS daily_site_sessions_site_visitor_idx ON daily_site_sessions(site_id,visitor_id);

-- The worker claims pending inbox rows in id order. The pending index was on
-- available_at, so every claim read all pending rows and sorted them; under a
-- backlog that is the whole backlog, a hundred rows at a time.
CREATE INDEX IF NOT EXISTS event_inbox_pending_id_idx ON event_inbox(id) WHERE processed_at IS NULL;

-- Retention removes processed inbox rows by processed_at in bounded batches.
-- Without an index each batch scanned the whole inbox, which keeps every
-- processed payload for the debug window.
CREATE INDEX IF NOT EXISTS event_inbox_processed_idx ON event_inbox(processed_at) WHERE processed_at IS NOT NULL;
