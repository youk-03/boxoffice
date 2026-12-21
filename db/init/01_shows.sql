-- Tables needed by GET /v1/shows (design.md section 3).
-- Postgres runs the files in this folder in name order, once, on an empty volume.

CREATE TABLE hall (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name    text NOT NULL,
    address text NOT NULL
);

CREATE TABLE performer (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name             text NOT NULL,
    performance_type text NOT NULL -- e.g. 'band', 'singer', 'dj'
);

CREATE TABLE show (
    id                         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name                       text        NOT NULL,
    start_time                 timestamptz NOT NULL,
    hall_id                    bigint      NOT NULL REFERENCES hall (id),
    max_places_per_reservation integer     NOT NULL CHECK (max_places_per_reservation > 0)
);

-- Postgres does not index foreign key columns by itself.
CREATE INDEX show_hall_id_idx ON show (hall_id);

-- Many-to-many: one row per (show, performer) pair.
CREATE TABLE show_performer (
    show_id      bigint NOT NULL REFERENCES show (id),
    performer_id bigint NOT NULL REFERENCES performer (id),
    PRIMARY KEY (show_id, performer_id)
);
