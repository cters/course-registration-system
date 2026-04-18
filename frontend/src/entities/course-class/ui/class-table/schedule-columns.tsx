import type {
  // ColumnDefWithLabelKey,
  Schedule as ScheduleType,
} from "@entities/course-class/model/types";
import { dayKeyFromIso } from "@entities/course-class/model/day-of-week";
import { ColumnDef } from "@shared/ui/table";

// const SCHEDULE_COLUMNS =
export function getScheduleColumns(tDay: (key: string) => string) {
  return [
    {
      key: "day_of_week",
      label: "Thứ",
      width: "15%",
      labelKey: "day",
      render: (value: number) => <>{tDay(dayKeyFromIso(value))}</>,
    },
    { key: "period", label: "Tiết", width: "18%", labelKey: "period" },
    { key: "room", label: "Phòng", width: "12%", labelKey: "room" },
    { key: "campus", label: "CS", width: "8%", labelKey: "campus" },
    { key: "bt_tn", label: "BT/TN", width: "10%", labelKey: "exercise-lab" },
    {
      key: "weeks",
      label: "Tuần học",
      width: "37%",
      labelKey: "weeks",
      render: (value: string[]) => (
        <div className="col-span-99">{value.join(", ")}</div>
      ),
    },
  ] satisfies ColumnDef<ScheduleType>[];
}
