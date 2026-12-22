-- Zones of a hall, and their price for each show (design.md section 3).

CREATE TABLE zone (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hall_id  bigint  NOT NULL REFERENCES hall (id),
    name     text    NOT NULL,
    type     text    NOT NULL CHECK (type IN ('seated', 'standing')),
    -- Seated zones: the number of their seats (seat rows come in part 3).
    capacity integer NOT NULL CHECK (capacity > 0),
    UNIQUE (hall_id, name),
    -- Lets zone_price check that a zone belongs to the show's hall (see below).
    UNIQUE (id, hall_id)
);

ALTER TABLE show ADD UNIQUE (id, hall_id);

-- The price of one zone for one show. A zone without a row here is not sold.
CREATE TABLE zone_price (
    show_id     bigint  NOT NULL,
    zone_id     bigint  NOT NULL,
    -- Copied from the show, so the two foreign keys below can compare it.
    hall_id     bigint  NOT NULL,
    price_cents integer NOT NULL CHECK (price_cents >= 0), -- EUR, never a float
    PRIMARY KEY (show_id, zone_id),
    -- Composite foreign keys: the show and the zone must be in the same hall.
    FOREIGN KEY (show_id, hall_id) REFERENCES show (id, hall_id),
    FOREIGN KEY (zone_id, hall_id) REFERENCES zone (id, hall_id)
);

CREATE INDEX zone_price_zone_id_idx ON zone_price (zone_id);
