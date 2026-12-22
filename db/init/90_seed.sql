-- Sample data for local development. Runs after every schema file (name order).
-- Rows are linked by name, not by hardcoded ids, so the identity columns stay in sync.

INSERT INTO hall (name, address) VALUES
    ('Olympia',    '28 boulevard des Capucines, 75009 Paris'),
    ('Le Trianon', '80 boulevard de Rochechouart, 75018 Paris');

INSERT INTO performer (name, performance_type) VALUES
    ('The Foxes', 'band'),
    ('Luna',      'singer');

INSERT INTO show (name, start_time, hall_id, max_places_per_reservation)
SELECT s.name, s.start_time, h.id, s.max_places
FROM (VALUES
    ('Rock Night',   timestamptz '2027-03-12 19:30:00+00', 'Olympia',    6),
    ('Jazz Evening', timestamptz '2027-04-03 18:00:00+00', 'Le Trianon', 4),
    -- Edge case on purpose: a show with no performers yet.
    ('Open Mic',     timestamptz '2027-05-01 20:00:00+00', 'Olympia',    2)
) AS s (name, start_time, hall_name, max_places)
JOIN hall h ON h.name = s.hall_name
ORDER BY s.start_time; -- a join has no fixed order; this keeps the ids predictable

INSERT INTO show_performer (show_id, performer_id)
SELECT s.id, p.id
FROM (VALUES
    ('Rock Night',   'The Foxes'),
    ('Rock Night',   'Luna'),
    ('Jazz Evening', 'Luna')
) AS link (show_name, performer_name)
JOIN show s      ON s.name = link.show_name
JOIN performer p ON p.name = link.performer_name;

-- Zones. Seated capacities stay small, because part 3 creates one row per seat.
INSERT INTO zone (hall_id, name, type, capacity)
SELECT h.id, z.name, z.type, z.capacity
FROM (VALUES
    ('Olympia',    'Orchestra', 'seated',   20, 1),
    ('Olympia',    'Balcony',   'seated',   10, 2),
    ('Olympia',    'Pit',       'standing', 50, 3),
    ('Le Trianon', 'Mezzanine', 'seated',   12, 4),
    ('Le Trianon', 'Floor',     'standing', 30, 5)
) AS z (hall_name, name, type, capacity, position)
JOIN hall h ON h.name = z.hall_name
ORDER BY z.position; -- keeps the ids predictable

-- Prices. Open Mic sells only the Pit on purpose: the other zones of the hall
-- must not appear in its details.
INSERT INTO zone_price (show_id, zone_id, hall_id, price_cents)
SELECT s.id, z.id, s.hall_id, zp.price_cents
FROM (VALUES
    ('Rock Night',   'Orchestra', 6500),
    ('Rock Night',   'Balcony',   4500),
    ('Rock Night',   'Pit',       3500),
    ('Jazz Evening', 'Mezzanine', 4000),
    ('Jazz Evening', 'Floor',     2500),
    ('Open Mic',     'Pit',       1000)
) AS zp (show_name, zone_name, price_cents)
JOIN show s ON s.name = zp.show_name
JOIN zone z ON z.name = zp.zone_name AND z.hall_id = s.hall_id;
