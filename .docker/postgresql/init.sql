CREATE TABLE entry (
    id BIGINT PRIMARY KEY,
    short_url_key varchar(255),
    long_url TEXT NOT NULL,
    accesses INT default null,
    last_access TIMESTAMPTZ NULL, 
    created_at TIMESTAMPTZ DEFAULT now() 
)