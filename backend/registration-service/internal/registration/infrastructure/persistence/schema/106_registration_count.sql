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

COMMENT ON TABLE go_registration_count IS 'Represents sharded counters for tracking real-time registration enrollment by class at HCMUT. Uses a sharding pattern where each class''s seat count is split across multiple shard rows to enable high-concurrency registration without contention bottlenecks. Each shard maintains a portion of the registration count and capacity for a class, allowing distributed writes during peak registration periods.';

COMMENT ON COLUMN go_registration_count.class_id IS 'Identifies the class section for which this registration count shard applies. Foreign key reference to go_class.class_id. Multiple rows can exist for the same class_id (one per shard_id) representing partitioned seat tracking.';

COMMENT ON COLUMN go_registration_count.shard_id IS 'Shard partition identifier for this class''s seat counter. Integer index (0, 1, 2, ...) dividing registration writes across shards to reduce lock contention. Part of composite primary key. Application distributes student registrations across shards using hash(student_id) % num_shards.';

COMMENT ON COLUMN go_registration_count.registration_count IS 'Number of successful registrations recorded in this shard for the class. Non-negative integer (0 or positive). Updated atomically when students enroll. Sum of registration_count across all shards for a class_id equals total enrollment.';

COMMENT ON COLUMN go_registration_count.max_capacity IS 'Total seat capacity for this class distributed to this shard. Part of the class''s total capacity when summed across all shards. Ensures registration_count <= max_capacity per CHECK constraint. Used to validate seat availability before allowing enrollment.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_count;
-- +goose StatementEnd