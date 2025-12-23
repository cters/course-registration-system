import type { ColumnDef } from "@shared/ui/table";
import type { Schedule as ScheduleType } from "@entities/course-class/model/types";

export const SCHEDULE_COLUMNS: ColumnDef<ScheduleType>[] = [
  { key: "day", label: "Thứ", width: "15%" },
  { key: "period", label: "Tiết", width: "18%" },
  { key: "room", label: "Phòng", width: "12%" },
  { key: "campus", label: "CS", width: "8%" },
  { key: "bt_tn", label: "BT/TN", width: "10%" },
  { key: "weeks", label: "Tuần học", width: "37%" },
];
