CREATE TABLE IF NOT EXISTS secrets (
    id            SERIAL PRIMARY KEY,
    secret_value  TEXT NOT NULL
);

INSERT INTO secrets (secret_value) VALUES ('top-secret-data-42');
