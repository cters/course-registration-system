import React from "react";
import { useTranslations } from "next-intl";
import { ColGroup, TableElement, TableHead } from "@shared/ui/table";
import { Chip, IdChip } from "@shared/ui/chip";
import { SwapClassInput } from "../../model/use-swap-class";
import { Course } from "@entities/course/@x/registration";
import { ClassType } from "@entities/course-class";

import styles from "./index.module.css";

export function SwapClassTableView({
  data,
  isLoading,
  error,
  action,
  classInfo,
  subject,
}: {
  data: ClassType[] | undefined;
  isLoading: boolean;
  error: any;
  action?: React.ReactNode | ((row: SwapClassInput) => React.ReactNode);
  classInfo: ClassType;
  subject: Course;
}) {
  const renderAction = React.useCallback(
    (row: SwapClassInput) => {
      if (!action) return null;
      return typeof action === "function" ? action(row) : action;
    },
    [action],
  );

  const t = useTranslations();

  if (isLoading) return <div>Loading classes...</div>;
  if (error) return <div>Error loading classes</div>;

  return (
    <div className="w-full">
      <TableElement className={styles.table}>
        <ColGroup widths={["8%", "8%", "6%", "16%", "6%", "6%", "32%", "4%"]} />
        <TableHead
          columns={[
            t("classInfo.group-class"),
            t("classInfo.enrolled_capacity"),
            t("schedule.day"),
            t("schedule.period"),
            t("schedule.room"),
            t("schedule.campus"),
            t("schedule.weeks"),
            "#",
          ]}
        />
        {data?.map((item, idx: number) => (
          <tbody className={styles.class} key={idx}>
            <tr>
              <td rowSpan={item.schedules.length} className="align-middle! p-0">
                <IdChip text={item.group_class} />
              </td>
              <td rowSpan={item.schedules.length} className="align-middle! p-0">
                <Chip
                  variant="enrolled"
                  size="sm"
                  status="available"
                  className="max-md:mt-0.5"
                >
                  {item.enrolled}
                </Chip>
              </td>
              <td
                className="whitespace-normal wrap-break-word"
                data-label={t("schedule.day")}
                data-type="Thứ"
              >
                {item.schedules[0]["day_of_week"]}
              </td>
              <td data-label={t("schedule.period")} data-type="Tiết">
                {item.schedules[0].period.join("|\u200B")}
              </td>
              <td data-label={t("schedule.room")} data-type="Phòng">
                {item.schedules[0].room}
              </td>
              <td data-label={t("schedule.campus")} data-type="CS">
                {item.schedules[0].campus}
              </td>
              <td
                className="whitespace-normal wrap-break-word"
                data-label={t("schedule.weeks")}
                data-type="Tuần"
              >
                {/* {item.schedules[0].weeks.join("|\u200B")} */}
                <WeekBadges weeks={item.schedules[0].weeks} />
              </td>
              <td
                rowSpan={item.schedules.length}
                className="align-top! p-0 text-center"
              >
                {renderAction({
                  subject_code: subject.code,
                  subject_name: subject.name,
                  new_class_id: item.class_id,
                  new_group_class: item.group_class,
                  group_class: classInfo.group_class,
                })}
              </td>
            </tr>
            {item.schedules.map((sch, schIdx) => {
              if (schIdx <= 0) return null;
              return (
                <tr className="border-t-2 border-black/5" key={schIdx}>
                  <td data-label={t("schedule.day")} data-type="Thứ">
                    {sch["day_of_week"]}
                  </td>
                  <td data-label={t("schedule.period")} data-type="Tiết">
                    {sch.period.join("|\u200B")}
                  </td>
                  <td data-label={t("schedule.room")} data-type="Phòng">
                    {sch.room}
                  </td>
                  <td data-label={t("schedule.campus")} data-type="CS">
                    {sch.campus}
                  </td>
                  <td
                    className="whitespace-normal wrap-break-word"
                    data-label={t("schedule.weeks")}
                  >
                    {/* {sch.weeks.join("|\u200B")} */}
                    <WeekBadges weeks={sch.weeks} />
                  </td>
                </tr>
              );
            })}
          </tbody>
        ))}
      </TableElement>
    </div>
  );
}

function WeekBadges({ weeks }: { weeks: Array<string | number> }) {
  return (
    <div className="flex max-w-[180px] flex-wrap gap-1">
      {weeks.map((week, index) => (
        <span
          key={`${week}-${index}`}
          className="
            inline-flex h-5 min-w-5 items-center justify-center rounded
            border border-blue-200 bg-blue-50 px-1
            text-[10px] font-medium leading-none text-blue-700
          "
        >
          {week}
        </span>
      ))}
    </div>
  );
}
