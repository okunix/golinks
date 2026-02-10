BEGIN;

CREATE TABLE IF NOT EXISTS links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    address TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%FT%TZ')) -- iso8601
);

CREATE TABLE IF NOT EXISTS visits(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    link_id INTEGER NOT NULL REFERENCES links(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (strftime('%FT%TZ')), -- iso8601
    ip_address TEXT,
    user_agent TEXT
);

CREATE INDEX IF NOT EXISTS links_name_idx ON links(name);
CREATE INDEX IF NOT EXISTS links_slug_idx ON links(slug);
CREATE INDEX IF NOT EXISTS links_address_idx ON links(address);
CREATE INDEX IF NOT EXISTS visit_link_id_idx ON visits(link_id);

CREATE VIEW IF NOT EXISTS links_view(
    id, 
    name, 
    slug,
    address, 
    created_at, 
    visits, 
    latest_visit
) AS 
SELECT l.id, l.name, l.slug, l.address, l.created_at, COUNT(v.id) AS visits, MAX(v.created_at) AS latest_visit
FROM links l LEFT JOIN visits v ON v.link_id = l.id GROUP BY l.id ORDER BY latest_visit DESC;

COMMIT;
