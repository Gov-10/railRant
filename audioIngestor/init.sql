BEGIN;
CREATE TABLE IF NOT EXISTS audio_file (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id UUID NOT NULL UNIQUE,
    ip_address TEXT NOT NULL,
    train_pnr TEXT,
    train_number INT NOT NULL,
    latitude TEXT NOT NULL,
    longitude TEXT NOT NULL,
    source TEXT NOT NULL,
    destination TEXT NOT NULL,
    file_key TEXT NOT NULL UNIQUE,
    role TEXT DEFAULT 'passenger',
    status TEXT DEFAULT 'ps_generated',
    travel_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    verified BOOLEAN DEFAULT FALSE,
    resolved BOOLEAN DEFAULT FALSE,
    resolved_at TIMESTAMPTZ,
    trivial BOOLEAN DEFAULT FALSE,
    access_key TEXT NOT NULL UNIQUE
);
CREATE INDEX IF NOT EXISTS idx ON audio_file USING hash(event_id);
CREATE TABLE IF NOT EXISTS outbox_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    aggregate_type TEXT NOT NULL,
    aggregate_id UUID NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ,
    uploaded BOOLEAN DEFAULT FALSE,
    resolved BOOLEAN DEFAULT FALSE
);
CREATE INDEX IF NOT EXISTS idx2 ON outbox_events (id) WHERE published_at IS NULL;
CREATE INDEX IF NOT EXISTS idx3 ON outbox_events USING hash(aggregate_id);
COMMIT;

