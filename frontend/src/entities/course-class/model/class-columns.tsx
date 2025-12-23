import type { ColumnDef } from "@shared/ui/table";
import { Class as ClassType } from "../model/types";
import { Chip } from "@shared/ui/chip/chip";

export const BASE_CLASS_COLUMNS: ColumnDef<ClassType>[] = [
  { label: "Nhóm lớp", key: "group_class", width: "7.5%" },
  {
    label: "Dk/Sĩ số",
    key: "enrolled",
    width: "9%",
    render: (value: any) => (
      // <span
      //   className={`bg-amber-200 ${value === "0/0" ? "text-gray-400" : ""}`}
      // >
      //   {value}
      // </span>
      <Chip variant="enrolled" size="sm" status="available">
        {value}
      </Chip>
    ),
  },
  { label: "Ngôn ngữ", key: "language", width: "9%" },
  // { label: "Nhóm LT", key: "theoryGroup", width: "12%" },
  { label: "Giảng viên", key: "theory_lecturer", width: "20%" },
  // { label: "Nhóm BT", key: "practiceGroup", width: "12%" },
  {
    label: "Giảng viên BT/TN",
    key: "practice_lecturer",
    width: "20%",
  },
  { label: "Sĩ số LT", key: "theory_capacity", width: "8.5%" },
];
