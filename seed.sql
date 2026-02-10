BEGIN;

-- Insert sample links
INSERT INTO links (name, slug, address, created_at) VALUES
    ('Google', 'google', 'https://www.google.com', '2024-01-15T10:30:00Z'),
    ('GitHub', 'gh', 'https://github.com', '2024-01-16T14:20:00Z'),
    ('Stack Overflow', 'so', 'https://stackoverflow.com', '2024-01-17T09:15:00Z'),
    ('MDN Web Docs', 'mdn', 'https://developer.mozilla.org', '2024-01-18T11:45:00Z'),
    ('Reddit Programming', 'reddit-prog', 'https://reddit.com/r/programming', '2024-01-19T16:00:00Z'),
    ('Hacker News', 'hn', 'https://news.ycombinator.com', '2024-01-20T08:30:00Z'),
    ('YouTube', 'yt', 'https://www.youtube.com', '2024-01-21T13:10:00Z'),
    ('Wikipedia', 'wiki', 'https://www.wikipedia.org', '2024-01-22T15:25:00Z'),
    ('Product Hunt', 'ph', 'https://www.producthunt.com', '2024-01-23T10:00:00Z'),
    ('Dev.to', 'devto', 'https://dev.to', '2024-01-24T12:40:00Z');

-- Insert sample visits for various links
-- Google link (id: 1) - most popular
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (1, '2024-01-15T10:35:00Z', '192.168.1.100'),
    (1, '2024-01-15T14:20:00Z', '10.0.0.50'),
    (1, '2024-01-16T09:15:00Z', '172.16.0.25'),
    (1, '2024-01-17T11:30:00Z', '192.168.1.101'),
    (1, '2024-01-18T16:45:00Z', '10.0.0.51'),
    (1, '2024-01-20T10:00:00Z', '192.168.1.102'),
    (1, '2024-01-22T13:15:00Z', '172.16.0.26');

-- GitHub link (id: 2)
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (2, '2024-01-16T15:00:00Z', '192.168.1.100'),
    (2, '2024-01-17T10:30:00Z', '10.0.0.52'),
    (2, '2024-01-19T14:15:00Z', '172.16.0.27'),
    (2, '2024-01-21T09:45:00Z', '192.168.1.103'),
    (2, '2024-01-23T16:20:00Z', '10.0.0.53');

-- Stack Overflow link (id: 3)
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (3, '2024-01-17T10:00:00Z', '192.168.1.104'),
    (3, '2024-01-18T13:30:00Z', '10.0.0.54'),
    (3, '2024-01-20T15:45:00Z', '172.16.0.28'),
    (3, '2024-01-22T11:20:00Z', '192.168.1.105');

-- MDN Web Docs link (id: 4)
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (4, '2024-01-18T12:00:00Z', '192.168.1.106'),
    (4, '2024-01-19T14:30:00Z', '10.0.0.55'),
    (4, '2024-01-21T10:15:00Z', '172.16.0.29');

-- Reddit Programming link (id: 5)
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (5, '2024-01-19T17:00:00Z', '192.168.1.107'),
    (5, '2024-01-20T09:30:00Z', '10.0.0.56'),
    (5, '2024-01-22T14:45:00Z', '172.16.0.30'),
    (5, '2024-01-23T11:00:00Z', '192.168.1.108'),
    (5, '2024-01-24T16:30:00Z', '10.0.0.57');

-- Hacker News link (id: 6)
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (6, '2024-01-20T09:00:00Z', '192.168.1.109'),
    (6, '2024-01-21T13:45:00Z', '10.0.0.58');

-- YouTube link (id: 7) - second most popular
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (7, '2024-01-21T14:00:00Z', '192.168.1.110'),
    (7, '2024-01-22T10:30:00Z', '10.0.0.59'),
    (7, '2024-01-22T15:15:00Z', '172.16.0.31'),
    (7, '2024-01-23T09:00:00Z', '192.168.1.111'),
    (7, '2024-01-23T17:45:00Z', '10.0.0.60'),
    (7, '2024-01-24T11:30:00Z', '172.16.0.32');

-- Wikipedia link (id: 8)
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (8, '2024-01-22T16:00:00Z', '192.168.1.112'),
    (8, '2024-01-23T12:30:00Z', '10.0.0.61'),
    (8, '2024-01-24T14:15:00Z', '172.16.0.33');

-- Product Hunt link (id: 9)
INSERT INTO visits (link_id, created_at, ip_address) VALUES
    (9, '2024-01-23T11:00:00Z', '192.168.1.113');

-- Dev.to link (id: 10) - no visits yet

COMMIT;
