import { ColumnDef } from "@shared/ui/table";
import { Class as ClassType } from "../../model/types";
import { Chip } from "@shared/ui/chip/chip";

export const BASE_CLASS_COLUMNS = [
  {
    label: "Nhóm lớp",
    key: "group_class",
    width: "7.5%",
    labelKey: "group-class",
    // dataType: "Nhóm lớp",
  },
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
    labelKey: "enrolled_capacity",
    // dataType: "ĐK/Sĩ số",
  },
  {
    label: "Ngôn ngữ",
    key: "language",
    width: "9%",
    labelKey: "lang",
    // dataType: "Ngôn ngữ",
  },
  {
    label: "Nhóm LT",
    key: "theory_group",
    width: "12%",
    labelKey: "lecture-class",
    // dataType: "Nhóm LT",
  },
  {
    label: "Giảng viên",
    key: "theory_lecturer",
    width: "20%",
    labelKey: "lecturer",
    render: (value: any) => (
      <span className={`${!value ? "text-gray-400" : ""}`}>
        {value || "Chưa có giảng viên"}
      </span>
    ),
    // dataType: "Giảng viên",
  },
  {
    label: "Nhóm BT",
    key: "practice_group",
    width: "12%",
    labelKey: "exercise-class",
    // dataType: "Nhóm BT",
  },
  {
    label: "Giảng viên BT/TN",
    key: "practice_lecturer",
    width: "20%",
    labelKey: "exercise-lecturer",
    render: (value: any) => (
      <span className={`${!value ? "text-gray-400" : ""}`}>
        {value || "Chưa có giảng viên"}
      </span>
    ),
    // dataType: "Giảng viên BT/TN",
  },
  {
    label: "Sĩ số LT",
    key: "theory_capacity",
    width: "9%",
    labelKey: "lecture-capacity",
    // dataType: "Sĩ số LT",
  },
] satisfies ColumnDef<ClassType>[];
