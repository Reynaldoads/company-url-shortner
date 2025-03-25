CREATE OR REPLACE VIEW total_acessos_por_url AS
SELECT short_url_key, long_url, accesses, last_access
FROM entry
ORDER BY accesses DESC;

CREATE OR REPLACE VIEW total_acessos AS
SELECT SUM(accesses) AS total_acessos
FROM entry;

CREATE OR REPLACE VIEW total_urls_geradas AS
SELECT COUNT(*) AS total_urls
FROM entry;

CREATE OR REPLACE VIEW urls_mais_acessadas_ultima_hora AS
SELECT short_url_key, long_url, accesses, last_access
FROM entry
WHERE last_access >= NOW() - INTERVAL '1 hour'
ORDER BY accesses DESC;

CREATE OR REPLACE VIEW urls_mais_acessadas AS
SELECT short_url_key, long_url, accesses, last_access
FROM entry
WHERE accesses = (SELECT MAX(accesses) FROM entry);