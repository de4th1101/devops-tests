CREATE TABLE IF NOT EXISTS jobs (
    id           SERIAL PRIMARY KEY,
    payload      TEXT NOT NULL,
    processed_at TIMESTAMPTZ DEFAULT NOW()
);
