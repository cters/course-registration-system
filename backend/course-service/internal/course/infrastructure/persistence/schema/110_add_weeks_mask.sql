-- +goose Up
-- +goose StatementBegin
-- ============================================================================
-- Migration: Add weeks_mask bitmask column to go_schedule
-- ============================================================================
--
-- PURPOSE:
-- Convert the TEXT-based weeks column (e.g., "35|36|37|38|39")
-- to a BIGINT bitmask for O(1) week overlap checking.
--
-- BITMASK ENCODING:
-- For week W, set bit (W-1) to 1.
-- Example: weeks = "35|36|37"
--   → bit 34 = 1, bit 35 = 1, bit 36 = 1
--   → weeks_mask = (1::bigint << 34) | (1::bigint << 35) | (1::bigint << 36)
--
-- NOTES:
-- - BIGINT supports 64 bits → weeks 1-64
-- - Week numbers typically range from 1-53 in a year
-- - This is safe for all realistic academic week numbers
-- ============================================================================

-- Step 1: Add the new column with default value 0
ALTER TABLE IF EXISTS go_schedule ADD COLUMN IF NOT EXISTS weeks_mask BIGINT NOT NULL DEFAULT 0;

-- +goose StatementEnd

-- +goose StatementBegin

-- Step 2: Create a function to convert weeks TEXT to bitmask
-- This handles:
-- - NULL or empty weeks
-- - Pipe-separated format: "35|36|37"
-- - Comma-separated format: "35,36,37" (fallback)
-- - Invalid week numbers (silently skipped)
-- - Week numbers outside 1-64 range (silently skipped)
CREATE OR REPLACE FUNCTION weeks_text_to_bitmask(weeks_text TEXT)
RETURNS BIGINT AS $$
DECLARE
    result BIGINT := 0;
    week_num INT;
    week_str TEXT;
    delimiter TEXT;
BEGIN
    -- Handle NULL or empty
    IF weeks_text IS NULL OR weeks_text = '' THEN
        RETURN 0;
    END IF;
    
    -- Detect delimiter (pipe or comma)
    IF position('|' in weeks_text) > 0 THEN
        delimiter := '|';
    ELSE
        delimiter := ',';
    END IF;
    
    -- Split and process each week
    FOREACH week_str IN ARRAY string_to_array(weeks_text, delimiter)
    LOOP
        -- Trim whitespace and attempt conversion
        week_str := trim(week_str);
        
        -- Skip empty strings
        IF week_str = '' THEN
            CONTINUE;
        END IF;
        
        -- Try to convert to integer
        BEGIN
            week_num := week_str::INT;
            
            -- Only set bit for valid week range (1-64)
            -- Bit position is (week - 1) to support week 1 at bit 0
            IF week_num >= 1 AND week_num <= 64 THEN
                result := result | (1::bigint << (week_num - 1));
            END IF;
        EXCEPTION WHEN OTHERS THEN
            -- Invalid number, skip silently
            NULL;
        END;
    END LOOP;
    
    RETURN result;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- +goose StatementEnd

-- +goose StatementBegin

-- Step 3: Backfill weeks_mask from existing weeks data
-- Only update rows where weeks_mask is still 0 and weeks is not null/empty
UPDATE go_schedule
SET weeks_mask = weeks_text_to_bitmask(weeks)
WHERE weeks IS NOT NULL 
  AND weeks != ''
  AND weeks_mask = 0;

-- +goose StatementEnd

-- +goose StatementBegin

-- Step 4: Create index on weeks_mask for efficient overlap queries
-- Useful for checking schedule conflicts by week overlap
CREATE INDEX IF NOT EXISTS idx_go_schedule_weeks_mask 
ON go_schedule(weeks_mask) 
WHERE weeks_mask != 0;

-- +goose StatementEnd

-- +goose StatementBegin

-- Step 5: Add a comment documenting the column
COMMENT ON COLUMN go_schedule.weeks_mask IS 'Optimized bitmask representation encoding which academic weeks this schedule occurs in. Each bit position represents a week: bit (week_number - 1) is set to 1 if class meets in that week. Example: weeks "35|36|37" encodes as bitmask with bits 34, 35, 36 set. Supports weeks 1-64 (covers all realistic academic calendars). Enables O(1) bitwise operations for schedule conflict detection and week overlap queries, avoiding expensive text parsing. Derived from and synchronized with the TEXT-based weeks column.';

-- +goose StatementEnd

-- ============================================================================
-- +goose Down
-- ============================================================================

-- +goose StatementBegin

-- Remove the index
DROP INDEX IF EXISTS idx_go_schedule_weeks_mask;

-- +goose StatementEnd

-- +goose StatementBegin

-- Remove the column
ALTER TABLE go_schedule DROP COLUMN IF EXISTS weeks_mask;

-- +goose StatementEnd

-- +goose StatementBegin

-- Drop the helper function
DROP FUNCTION IF EXISTS weeks_text_to_bitmask(TEXT);

-- +goose StatementEnd
