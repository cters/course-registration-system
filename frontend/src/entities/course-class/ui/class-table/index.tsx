import {
  TableElement,
  ColGroup,
  TableHead,
  Table,
  withWidths,
  ColumnDef,
} from "@shared/ui/table";
import React from "react";
import { cn } from "@shared/lib/cn";
import {
  Class as ClassType,
  Schedule as ScheduleType,
} from "../../model/types";
import { BASE_CLASS_COLUMNS } from "./class-columns";
import { getScheduleColumns } from "./schedule-columns";
import { useTranslations } from "next-intl";

import styles from "./style.module.css";

export function ClassTable({ data }: { data: ClassType[] }) {
  const t = useTranslations();
  const scheduleColumnsLabel = getScheduleColumns((key) =>
    t(`schedule.days.${key}`),
  ).map((col) => ({
    ...col,
    label: t(`schedule.${col.labelKey}`),
  }));

  const scheduleColumns = withWidths<ScheduleType>(scheduleColumnsLabel, {
    day: "10%",
    weeks: "42%",
  });

  const classColumns: ColumnDef<ClassType>[] = BASE_CLASS_COLUMNS.map(
    ({ labelKey, ...col }) => ({
      ...col,
      label: t(`classInfo.${labelKey}`),
    }),
  );

  return (
    <TableElement
      bordered
      rounded
      responsive={true}
      className={styles.class_table}
    >
      <ColGroup widths={classColumns.map((col) => col.width || "auto")} />
      <TableHead columns={classColumns.map((col) => col.label)} colored />
      <tbody>
        {data.map((entry, entryIndex) => (
          <React.Fragment key={entry?.class_id || entryIndex}>
            <tr
              key={entry?.class_id || entryIndex}
              className={styles.bottom_border}
            >
              {classColumns.map((col, columnIndex) => {
                const k = col.key as Exclude<keyof ClassType, "schedules">;
                const value = entry[k];
                return (
                  <td key={col.label + columnIndex} data-label={col.label}>
                    {col.render
                      ? col.render(value, entry)
                      : String(value ?? "")}
                  </td>
                );
              })}
            </tr>
            <tr>
              <td className="text-left p-2.5">Lịch học</td>
              <td colSpan={9} className={cn(styles.noPadding)}>
                <Table
                  className={styles.schedule_table}
                  columns={scheduleColumns}
                  data={entry.schedules || []}
                  responsive
                />
              </td>
            </tr>
          </React.Fragment>
        ))}
        {/* <tr className={styles.bottom_border}>
          <td data-label="Nhóm Lớp">L08_L16</td>
          <td data-label="Dk/Sĩ số">19/20</td>
          <td data-label="Ngôn ngữ">V</td>
          <td data-label="Nhóm LT">L08</td>
          <td data-label="Giảng viên">Trực tuyến</td>
          <td data-label="Nhóm BT">L16</td>
          <td data-label="Giảng viên BT/TN"></td>
          <td data-label="Sĩ số LT"></td>
        </tr>
        <tr>
          <td className="text-left p-2.5"></td>
          <td colSpan={9} className={styles.noPadding}>
            <ScheduleTable />
          </td>
        </tr> */}
      </tbody>
    </TableElement>
  );
}
