-- What an administrator has asked the trackers of one site to do, changed from
-- the console instead of by redeploying the application that carries the tracker.
-- A site without a row collects everything, which is what every site did before.
CREATE TABLE site_collection_controls (
  site_id uuid PRIMARY KEY REFERENCES sites(id) ON DELETE CASCADE,
  collection_enabled boolean NOT NULL DEFAULT true,
  -- The share of visitors, not of events: half of a visit answers no question.
  sample_rate int NOT NULL DEFAULT 100 CHECK (sample_rate BETWEEN 1 AND 100),
  disabled_features text[] NOT NULL DEFAULT '{}',
  updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
