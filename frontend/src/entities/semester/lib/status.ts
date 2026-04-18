import type { SelectProps } from "antd";
import type { SemesterStatus } from "../model/types";

export const semesterStatusMap: Record<
  SemesterStatus,
  { label: string; className: string }
> = {
  active: {
    label: "Đang diễn ra",
    className: "border-emerald-200 bg-emerald-50 text-emerald-700",
  },
  upcoming: {
    label: "Sắp tới",
    className: "border-amber-200 bg-amber-50 text-amber-700",
  },
  completed: {
    label: "Đã kết thúc",
    className: "border-slate-200 bg-slate-100 text-slate-600",
  },
};

export const semesterStatusOptions: SelectProps["options"] = [
  { value: "upcoming", label: "Sắp tới" },
  { value: "active", label: "Đang diễn ra" },
  { value: "completed", label: "Đã kết thúc" },
];
