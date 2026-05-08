DELETE FROM go_registration_count;

\COPY go_registration_count (class_id, shard_id, registration_count, max_capacity) FROM '/data/registration_count.csv' DELIMITER ',' CSV HEADER;
