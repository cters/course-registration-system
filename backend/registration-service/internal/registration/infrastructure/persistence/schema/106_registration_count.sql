-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration_count (
        class_id INT PRIMARY KEY,
        registration_count INT NOT NULL DEFAULT 0 CHECK (registration_count >= 0),
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_registration_count_updated 
    ON go_registration_count(updated_at DESC);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_registration_count_count 
    ON go_registration_count(registration_count DESC)
    WHERE registration_count > 0;

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_go_registration_count_updated_at
    BEFORE UPDATE ON go_registration_count
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_count;
-- +goose StatementEnd