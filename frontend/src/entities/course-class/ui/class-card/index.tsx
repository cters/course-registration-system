import React from "react";
import { Button } from "@shared/ui/button";
import { Table, ColumnDef } from "@shared/ui/table";
import {
  /*ScheduleType, ClassType,*/ Class as ClassType,
  Schedule as ScheduleType,
} from "../../model/types";
import styles from "./style.module.css";
import TableRowCard from "@shared/ui/table-row-card";

type ClassProps = {
  columns: ColumnDef<ClassType>[];

  data: any;
  schedules?: ColumnDef<ScheduleType>[];
};

export const ClassCard: React.FC<ClassProps> = ({
  columns = [],
  data = {},
  schedules = [],
}) => {
  const headerChildren = columns.map((col) => {
    const value = data?.[col.key as any];
    return (
      <td
        key={String(col.key)}
        className={col.className}
        data-label={col.label}
      >
        {col.render ? col.render(value, data) : value ?? ""}
      </td>
    );
  });

  const scheduleRows = Array.isArray(data?.schedules) ? data.schedules : [];

  return (
    <TableRowCard
      divider
      stroke="inner"
      header={{
        as: "tr",
        props: {
          className: styles.class_header,
          children: headerChildren,
        },
      }}
      body={{ props: { className: styles.class_body } }}
    >
      <td colSpan={9}>
        <Table
          size={"sm"}
          coloredHeader
          className={styles.schedule_table}
          columns={[
            // {
            //   key: "day",
            //   label: "Thứ",
            //   width: "w-[10%]",
            // },
            // { key: "period", label: "Tiết", width: "w-[18%]" },
            // { key: "room", label: "Phòng", width: "w-[12%]" },
            // { key: "campus", label: "CS", width: "w-[8%]" },
            // { key: "type", label: "BT/TN", width: "w-[10%]" },
            // { key: "weeks", label: "Tuần học", width: "w-[42%]" },
            ...schedules,
          ]}
          data={[
            {
              day: "Chủ nhật",
              period: [1, 2],
              room: "Phòng 101",
              campus: "CS1",
              bt_tn: true,
              weeks: [1],
            },
            {
              day: "Chủ nhật",
              period: [1, 2],
              room: "Phòng 101",
              campus: "CS1",
              bt_tn: true,
              weeks: [1],
            },
            ...scheduleRows,
          ]}
          responsive
          label="Lịch học"
        />
      </td>
    </TableRowCard>
  );
};
