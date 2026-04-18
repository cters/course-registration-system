"use client";

import * as React from "react";
import { Select } from "antd";
import { cn } from "@shared/lib/cn";
import { range } from "@shared/lib/number/range";

type WeekSelectProps = {
  value?: number | "all";
  onChange?: (week: number | "all") => void;

  min?: number; // default 1
  max?: number; // default 15 (thường 15 tuần)
  placeholder?: string;

  disabled?: boolean;
  triggerClassName?: string;

  showAll?: boolean;
  allLabel?: React.ReactNode;

  /** Custom label, ví dụ: (w) => `Week ${w}` */
  formatLabel?: (week: number) => React.ReactNode;
  visibleItems?: number;
};

export function WeekSelect({
  value,
  onChange,
  min = 1,
  max = 15,
  placeholder = "Chọn tuần",
  disabled,
  triggerClassName,
  showAll = true,
  allLabel = "Tất cả",
  formatLabel,
}: WeekSelectProps) {
  const weeks = React.useMemo(() => range(min, max + 1), [min, max]);

  const options = React.useMemo(() => {
    const opts: { value: string | number; label: React.ReactNode }[] = [];
    if (showAll) opts.push({ value: "all", label: allLabel });
    for (const w of weeks) {
      opts.push({
        value: w,
        label: formatLabel ? formatLabel(w) : `Tuần ${w}`,
      });
    }
    return opts;
  }, [weeks, showAll, allLabel, formatLabel]);

  return (
    <Select
      size="large"
      value={value === undefined ? undefined : value}
      onChange={(v) => onChange?.(v === "all" ? "all" : Number(v))}
      disabled={disabled}
      placeholder={placeholder}
      options={options}
      className={cn("min-w-32 w-1/5", triggerClassName)}
      popupMatchSelectWidth={false}
      getPopupContainer={(node) =>
        node?.parentElement ? node.parentElement : document.body
      }
    />
  );
}
