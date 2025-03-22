CREATE SCHEMA IF NOT EXISTS shortener;

CREATE TABLE IF NOT EXISTS shortener.entry (
    id BIGSERIAL PRIMARY KEY,
    short_url_key VARCHAR(10) UNIQUE NOT NULL, 
    long_url TEXT NOT NULL,
    access INT default null,
    last_access TIMESTAMPTZ NULL, 
    created_at TIMESTAMPTZ DEFAULT now() 
)