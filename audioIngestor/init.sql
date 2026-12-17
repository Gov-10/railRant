BEGIN;
CREATE TABLE IF NOT EXISTS audio_file (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id UUID NOT NULL,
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
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx ON audio_file USING hash(event_id);
COMMIT;

