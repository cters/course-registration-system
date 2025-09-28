-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_room (
        room_id SERIAL PRIMARY KEY,
        room_name VARCHAR(100) NOT NULL,
        room_building VARCHAR(100) NOT NULL,
        room_capacity SMALLINT CHECK (room_capacity > 0),
        UNIQUE(room_name, room_building)
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_room;

-- +goose StatementEnd