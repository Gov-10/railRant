BEGIN;
    CREATE TABLE IF NOT EXISTS history (
        id BIGINT GENERATED ALWAYS AS IDENTITY,
        event_id UUID NOT NULL,
        complaint_type TEXT NOT NULL,
        train_number INT NOT NULL,
        latitude TEXT NOT NULL,
        longitude TEXT NOT NULL,
        source TEXT NOT NULL,
        destination TEXT NOT NULL,
        travel_date DATE NOT NULL,
        inference_result TEXT NOT NULL,
        PRIMARY KEY (id, travel_date),
        PRIMARY KEY (travel_date, train_number)
    ) PARTITION BY RANGE (travel_date);
    CREATE TABLE IF NOT EXISTS history_2026_12 PARTITION OF history FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
    CREATE TABLE IF NOT EXISTS history_2027_01 PARTITION OF history FOR VALUES FROM ('2027-01-02') TO ('2027-02-01');
    CREATE TABLE IF NOT EXISTS history_2027_02 PARTITION OF history FOR VALUES FROM ('2027-02-02') TO ('2027-03-01');
    CREATE TABLE IF NOT EXISTS history_default PARTITION OF history DEFAULT;
    CREATE INDEX IF NOT EXISTS idx1 ON history (id, travel_date);
    CREATE INDEX IF NOT EXISTS idx2 ON history (travel_date, train_number);
    CREATE INDEX IF NOT EXISTS idx3 ON history USING hash(train_number);
COMMIT;
