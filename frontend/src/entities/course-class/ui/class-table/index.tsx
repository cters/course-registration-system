import {
  TableElement,
  ColGroup,
  TableHead,
  Table,
  withWidths,
} from "@shared/ui/table";
import React from "react";
import { cn } from "@shared/utils/cn";
import {
  Class as ClassType,
  Schedule as ScheduleType,
} from "../../model/types";
import { BASE_CLASS_COLUMNS } from "../../model/class-columns";
import { SCHEDULE_COLUMNS } from "../../model/schedule-columns";
import styles from "./style.module.css";

export function ClassTable({ data }: { data: ClassType[] }) {
  const scheduleColumns = withWidths<ScheduleType>(SCHEDULE_COLUMNS, {
    day: "10%",
    weeks: "42%",
  });

  return (
    <TableElement
      bordered
      rounded
      responsive={true}
      className={styles.class_table}
    >
      <ColGroup widths={BASE_CLASS_COLUMNS.map((col) => col.width || "auto")} />
      <TableHead columns={BASE_CLASS_COLUMNS.map((col) => col.label)} colored />
      <tbody>
        {data.map((entry, entryIndex) => (
          <React.Fragment key={entry?.class_id || entryIndex}>
            <tr
              key={entry?.class_id || entryIndex}
              className={styles.bottom_border}
            >
              {BASE_CLASS_COLUMNS.map((col, columnIndex) => {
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
