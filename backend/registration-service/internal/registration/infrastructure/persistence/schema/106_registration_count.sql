-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration_count (
        class_id INT NOT NULL,
        shard_id INT NOT NULL,
        registration_count INT NOT NULL DEFAULT 0,
        max_capacity INT NOT NULL,
        PRIMARY KEY (class_id, shard_id),
        CONSTRAINT check_capacity CHECK (registration_count >= 0 AND registration_count <= max_capacity)
    );

CREATE INDEX IF NOT EXISTS idx_available_shards 
    ON go_registration_count (class_id) 
    WHERE (registration_count < max_capacity);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_count;
-- +goose StatementEnd