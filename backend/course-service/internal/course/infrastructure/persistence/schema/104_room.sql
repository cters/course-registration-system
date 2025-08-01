-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_room (
        room_id SERIAL PRIMARY KEY,
        room_name VARCHAR(255) NOT NULL,
        room_building VARCHAR(255) NOT NULL,
        capacity SMALLINT
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_room;

-- +goose StatementEnd