CREATE TABLE routes (
    id BIGINT NOT NULL PRIMARY KEY,
    name TEXT NOT NULL,
    city TEXT NOT NULL,
    description TEXT NOT NULL,
    duration_minutes INTEGER NOT NULL CHECK (duration_minutes >= 0),
    distance_meters INTEGER NOT NULL CHECK (distance_meters >= 0)
);

CREATE TABLE route_stops (
    route_id BIGINT NOT NULL REFERENCES routes (id) ON DELETE CASCADE,
    stop_order INTEGER NOT NULL CHECK (stop_order >= 1),
    name TEXT NOT NULL,
    stop_type TEXT NOT NULL CHECK (stop_type IN ('start', 'waypoint', 'end')),
    latitude DOUBLE PRECISION NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude DOUBLE PRECISION NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    PRIMARY KEY (route_id, stop_order)
);

CREATE TABLE route_tags (
    route_id BIGINT NOT NULL REFERENCES routes (id) ON DELETE CASCADE,
    tag TEXT NOT NULL,
    PRIMARY KEY (route_id, tag)
);
