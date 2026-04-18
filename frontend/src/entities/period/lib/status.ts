import type { SelectProps } from "antd";
import type { RegistrationPeriodStatus } from "../model/types";

export const periodStatusMap: Record<
  RegistrationPeriodStatus,
  { label: string; className: string }
> = {
  open: {
    label: "Đang mở",
    className: "border-emerald-200 bg-emerald-50 text-emerald-700",
  },
  closed: {
    label: "Đã đóng",
    className: "border-rose-200 bg-rose-50 text-rose-700",
  },
  upcoming: {
    label: "Sắp mở",
    className: "border-amber-200 bg-amber-50 text-amber-700",
  },
};

export const periodStatusOptions: SelectProps["options"] = [
  { value: "upcoming", label: "Sắp mở" },
  { value: "open", label: "Đang mở" },
  { value: "closed", label: "Đã đóng" },
];
