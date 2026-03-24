
-- Đồng bộ lại registration_count theo số lượng registration thực tế trong seed
WITH actual_counts AS (
  SELECT class_id, COUNT(*) as cnt
  FROM go_registration
  WHERE registration_status = 'success'
  GROUP BY class_id
)
UPDATE go_registration_count grc
SET registration_count = ac.cnt
FROM actual_counts ac
WHERE grc.class_id = ac.class_id
AND grc.shard_id = 0; -- just put all count into shard 0 for seed
