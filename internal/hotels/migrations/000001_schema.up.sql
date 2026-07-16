CREATE TABLE IF NOT EXISTS hotels (
    id             VARCHAR(50) PRIMARY KEY,
    name           VARCHAR(255) NOT NULL,
    description    TEXT,
    star_rating    INTEGER NOT NULL DEFAULT 0,
    overall_rating NUMERIC(3,1) NOT NULL DEFAULT 0,
    review_count   INTEGER NOT NULL DEFAULT 0,
    address        JSONB NOT NULL DEFAULT '{}',
    contact        JSONB NOT NULL DEFAULT '{}',
    amenities      TEXT[] NOT NULL DEFAULT '{}',
    policies       JSONB NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS rooms (
    room_id         VARCHAR(50) PRIMARY KEY,
    hotel_id        VARCHAR(50) NOT NULL REFERENCES hotels(id) ON DELETE CASCADE,
    type            VARCHAR(255),
    bed_type        VARCHAR(100),
    bed_count       INTEGER NOT NULL DEFAULT 0,
    max_occupancy   INTEGER NOT NULL DEFAULT 0,
    square_footage  INTEGER NOT NULL DEFAULT 0,
    price_per_night NUMERIC(10,2) NOT NULL DEFAULT 0,
    room_amenities  TEXT[] NOT NULL DEFAULT '{}',
    available_dates TEXT[] NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_rooms_hotel_id    ON rooms(hotel_id);
CREATE INDEX IF NOT EXISTS idx_hotels_star_rating ON hotels(star_rating);
CREATE INDEX IF NOT EXISTS idx_hotels_city        ON hotels((address->>'city'));
CREATE INDEX IF NOT EXISTS idx_hotels_amenities   ON hotels USING GIN(amenities);
