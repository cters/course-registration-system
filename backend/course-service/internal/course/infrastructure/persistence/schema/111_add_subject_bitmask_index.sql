-- +goose Up
-- +goose StatementBegin

-- Add bitmask_index column to go_subject for O(1) prerequisite checking
-- This index (0-63) is used to create bitmasks for fast prerequisite evaluation
-- 
-- STRATEGY: Only assign bitmask_index to subjects that are REFERENCED as prerequisites
-- With 100 subjects and ~27 requiring prerequisites, typically only ~20-30 subjects
-- are actually REFERENCED as prerequisites → single uint64 is sufficient!
--
-- Example:
--   Subject A requires: X, Y (tiên quyết)
--   Subject B requires: Y, Z (song hành)
--   → Only X, Y, Z need bitmask_index (they are referenced)
--   → A, B don't need index unless they are also prerequisites of other subjects

ALTER TABLE go_subject
ADD COLUMN IF NOT EXISTS bitmask_index SMALLINT UNIQUE;

-- Create index for faster lookup
CREATE INDEX IF NOT EXISTS idx_subject_bitmask_index ON go_subject(bitmask_index) WHERE bitmask_index IS NOT NULL;

-- Auto-assign bitmask_index ONLY to subjects that are REFERENCED as prerequisites
-- Prioritize by reference count (most referenced = lower index = checked more often)
DO $$
DECLARE
    subject_rec RECORD;
    current_index SMALLINT := 0;
BEGIN
    -- ONLY assign indices to subjects that ARE REFERENCED as prerequisites
    -- Ordered by reference count (most referenced first for cache efficiency)
    FOR subject_rec IN 
        SELECT p.prerequisite_id as subject_id, COUNT(*) as ref_count
        FROM go_prerequisite p
        JOIN go_subject s ON s.subject_id = p.prerequisite_id
        WHERE s.bitmask_index IS NULL
        GROUP BY p.prerequisite_id
        ORDER BY COUNT(*) DESC, p.prerequisite_id  -- Most referenced first
    LOOP
        IF current_index < 64 THEN
            UPDATE go_subject 
            SET bitmask_index = current_index 
            WHERE subject_id = subject_rec.subject_id;
            current_index := current_index + 1;
            
            RAISE NOTICE 'Assigned bitmask_index % to subject % (referenced % times)', 
                current_index - 1, subject_rec.subject_id, subject_rec.ref_count;
        ELSE
            RAISE WARNING 'Exceeded 64 prerequisite subjects! Subject % not indexed.', 
                subject_rec.subject_id;
        END IF;
    END LOOP;
    
    RAISE NOTICE 'Total subjects with bitmask_index: %', current_index;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_subject_bitmask_index;
ALTER TABLE go_subject DROP COLUMN IF EXISTS bitmask_index;
-- +goose StatementEnd
