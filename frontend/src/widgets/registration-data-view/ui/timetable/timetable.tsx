"use client";
import React, { useMemo, useState } from "react";

import {
  Timetable as UITimetable,
  DAY_KEYS,
  WeekSelect,
  buildBlockMap,
  getMaxCol,
  type Block,
} from "@entities/course-class";
import { type SubjectItem } from "@entities/registration";

import { classToTimetableBlocks } from "../../lib/timetable-mapper";
import { getWeekRange } from "../../lib/get-week-range";
import styles from "@entities/course-class/ui/timetable/style.module.css";
import { RegistrationOverview } from "../overview";

export function Timetable({
  // studentID,
  // periodID,
  data,
}: {
  // studentID: string | undefined;
  // periodID: string;s
  data: SubjectItem[] | undefined;
}) {
  //   console.log("Timetable rendered", timetableStyles);
  const periods = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12];
  // const { data, isLoading, isError, error } = useGetRegisClasses({
  //   studentID,
  //   periodID,
  // });ssss

  const registeredClass =
    data?.filter(
      (item: SubjectItem) => item.registration_status === "success",
    ) ?? [];
  const weekRange = useMemo(
    () => getWeekRange(registeredClass || []),
    [registeredClass],
  );
  const [week, setWeek] = useState<number | "all">("all");

  const blocks: Block[] = useMemo(
    () => classToTimetableBlocks(registeredClass, { week }),
    [registeredClass, week],
  );
  const blockAt = useMemo(() => buildBlockMap(blocks), [blocks]);

  // const blocks: Block[] = classToTimetableBlocks(registeredClass || []);
  // const blockAt = buildBlockMap(blocks);
  // console.log("Blocks:", blocks, blockAt, blockAt.get("1"));

  const occupied = Array.from({ length: 13 }, () => Array(7).fill(false));

  console.log("Occupied before:", occupied);

  //   const { setClasses } = useRegisteredClasses();
  return (
    <>
      <div className="flex justify-between items-center">
        <RegistrationOverview
          totalCredits={
            data?.reduce((acc, item) => acc + (item.course?.credits || 0), 0) ||
            0
          }
          totalSubjects={data?.length || 0}
        />
        <WeekSelect
          value={week}
          onChange={setWeek}
          min={weekRange.min}
          max={weekRange.max}
          showAll
          allLabel="Tất cả"
        />
      </div>
      <UITimetable>
        {periods.map((period) => (
          <tr key={period}>
            <td className={styles.periodCell}>{period}</td>
            {DAY_KEYS.map((_, dayIndex) => {
              if (occupied[period]?.[dayIndex]) return;
              const dayBlocks = blockAt.get(`${dayIndex + 1}`) ?? [];
              const b = dayBlocks.find((x) => x.start === period);

              // console.log("Checking block at:", dayIndex, b);

              if (b) {
                for (let p = period; p < period + b.span; p++) {
                  if (p === period) continue;
                  if (occupied[p]) occupied[p][dayIndex] = true;
                }

                if (b.block.length > 1) {
                  const wrapperStyle = {
                    gridTemplateRows: `repeat(${b.span}, minmax(0, 1fr))`,
                    gridTemplateColumns: `repeat(${getMaxCol(b.block, b.start, b.span)}, minmax(0, 1fr))`,
                  };

                  return (
                    <td
                      key={dayIndex}
                      className={`${styles.cell} relative overflow-hidden p-0`}
                      rowSpan={b.span}
                    >
                      <div
                        className="grid gap-x-1 gap-y-2 absolute inset-0 w-full"
                        style={wrapperStyle}
                      >
                        {b.block.map((blk) => {
                          const startRow = blk.startPeriod - period + 1;
                          console.log("Rendering block:", blk, { startRow });
                          return (
                            <React.Fragment key={blk.key}>
                              {typeof blk.content === "function"
                                ? blk.content({
                                    style: {
                                      gridRow: `${startRow} / span ${blk.span}`,
                                    },
                                  })
                                : blk.content}
                            </React.Fragment>
                          );
                        })}
                      </div>
                    </td>
                  );
                }

                return (
                  <td key={dayIndex} className={styles.cell} rowSpan={b.span}>
                    <div className="absolute inset-0">
                      {b.block[0].content()}
                    </div>
                  </td>
                );
              }

              return <td key={dayIndex} className={styles.cell}></td>;
            })}
          </tr>
        ))}
      </UITimetable>
    </>
  );
}
