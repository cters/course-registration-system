-- +goose Up
-- +goose StatementBegin
-- Thêm các cột mới vào bảng go_schedule để có đầy đủ thông tin lịch học
ALTER TABLE go_schedule 
ADD COLUMN IF NOT EXISTS time_slot VARCHAR(20), -- VD: "7:00-9:50", "13:00-15:50"
ADD COLUMN IF NOT EXISTS room_name VARCHAR(100), -- Tên phòng học
ADD COLUMN IF NOT EXISTS building VARCHAR(100); -- Tòa nhà

-- Thêm cột day_of_week_name để lưu tên thứ
ALTER TABLE go_schedule 
ADD COLUMN IF NOT EXISTS day_of_week_name VARCHAR(10);

-- Cập nhật dữ liệu từ day_of_week (số) sang day_of_week_name (tên)
UPDATE go_schedule SET day_of_week_name = 
    CASE day_of_week
        WHEN 2 THEN 'Monday'
        WHEN 3 THEN 'Tuesday'
        WHEN 4 THEN 'Wednesday'
        WHEN 5 THEN 'Thursday'
        WHEN 6 THEN 'Friday'
        WHEN 7 THEN 'Saturday'
        ELSE 'Sunday'
    END;

CREATE INDEX IF NOT EXISTS idx_go_schedule_class_id ON go_schedule(class_id);

CREATE INDEX IF NOT EXISTS idx_go_schedule_class_id_schedule_id ON go_schedule(class_id, schedule_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Xóa các cột đã thêm
ALTER TABLE go_schedule 
DROP COLUMN IF EXISTS time_slot,
DROP COLUMN IF EXISTS room_name,
DROP COLUMN IF EXISTS building;

-- Khôi phục kiểu dữ liệu cũ cho day_of_week
ALTER TABLE go_schedule 
ALTER COLUMN day_of_week TYPE SMALLINT;

-- +goose StatementEnd
