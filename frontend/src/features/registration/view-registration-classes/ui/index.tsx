"use client";

import { CourseRowCells } from "@entities/course/ui/course-row-cells";
import { Table } from "@shared/ui/table";
import TableRowCard from "@shared/ui/table-row-card";
import Image from "next/image";
import { useGetRegisClasses } from "../model/use-get-regis-classes";
import React from "react";
import { ClassTable } from "@entities/course-class/ui/class-table";
import { useRegisteredClasses } from "@entities/registration/model/regis-class-context";
type ActionsCtx = {
  course: any;
  classInfo: any;
  index: number;
};

export function ViewRegistrationClassess({
  studentID,
  periodID,

  locked,
  actions,
}: {
  studentID: string | undefined;
  periodID: string;

  locked?: boolean;
  actions?: React.ReactNode | ((ctx: ActionsCtx) => React.ReactNode);
}) {
  const { data, isLoading, isError, error } = useGetRegisClasses({
    studentID,
    periodID,
  });

  const { setClasses } = useRegisteredClasses();

  const mapped = React.useMemo(
    () =>
      (data ?? [])
        .filter((item: any) => {
          const s = String(
            item.registration_status ??
              item.status ??
              item.registrationStatus ??
              ""
          ).toLowerCase();

          return !["canceled", "cancelled", "cancled"].includes(s);
        })
        .map((item: any) => ({
          course_id: Number(item.course.id),
          class_id: Number(item.class_info.class_id),
        })),
    [data]
  );

  React.useEffect(() => {
    // Nếu muốn tránh “loading là clear list” thì chỉ set khi có data thật
    if (!data) return;
    setClasses(mapped);
  }, [data, mapped, setClasses]);

  const renderActions = React.useCallback(
    (ctx: ActionsCtx) => {
      if (!actions) return null;
      return typeof actions === "function" ? actions(ctx) : actions;
    },
    [actions]
  );

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap flex-1 gap-x-4 gap-y-2 flex-row">
        <div className="px-2.5 py-1.5 rounded-full bg-[#F1F5F9] text-[#55657F] border-[#E5E9F0] border">
          <p className="font-open-sans font-bold text-xs">
            Tổng số tín chỉ đăng ký: 17.0 (Dự thính: 0)
          </p>
        </div>
        <div className="px-2.5 py-1.5 rounded-full bg-[#F1F5F9] text-[#55657F] border-[#E5E9F0] border">
          <p className="font-open-sans font-bold text-xs">
            Tổng số môn: {data?.length}
          </p>
        </div>
      </div>

      <table className="rounded-lg  border-separate border-spacing-0 overflow-hidden max-md:block max-md:w-full">
        <colgroup>
          <col className="w-px" />
          <col />
          <col />
          <col />
          <col className="w-[20%] max-md:w-[17%]" />
          <col className="w-[13%] min-w-fit" />
        </colgroup>
        <tbody className="max-md:block max-md:w-full">
          {data?.map((item, idx) => {
            if (item.registration_status === "canceled") return null;
            return (
              <React.Fragment key={idx}>
                <TableRowCard
                  header={
                    <CourseRowCells
                      course={item.course}
                      rightCell={
                        !locked && item.IsActive ? (
                          renderActions({
                            course: item.course,
                            classInfo: item.class_info,
                            index: idx,
                          })
                        ) : (
                          <Image
                            src="/Lock.svg"
                            alt="Lock"
                            width={24}
                            height={24}
                            className="self-end-safe"
                          />
                        )
                      }
                    />
                  }
                >
                  <td colSpan={7}>
                    <ClassTable data={[item.class_info]} />
                  </td>
                </TableRowCard>
                <tr aria-hidden className="h-2">
                  <td colSpan={5} />
                </tr>
              </React.Fragment>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
