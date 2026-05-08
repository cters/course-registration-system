"use client";

import React from "react";
import Image from "next/image";
import TableRowCard from "@shared/ui/table-row-card";
import { CourseRowCells } from "@entities/course";
import { ClassTable } from "@entities/course-class";
import { type SubjectItem } from "@entities/registration";
import { RegistrationOverview } from "../overview";

export type ActionsCtx = {
  course: any;
  classInfo: any;
  index: number;
};

export function RegistrationList({
  data,
  locked,
  actions,
}: {
  data: SubjectItem[] | undefined;
  locked?: boolean;
  actions?: React.ReactNode | ((ctx: ActionsCtx) => React.ReactNode);
}) {
  const renderActions = React.useCallback(
    (ctx: ActionsCtx) => {
      if (!actions) return null;
      return typeof actions === "function" ? actions(ctx) : actions;
    },
    [actions],
  );

  return (
    <div className="flex flex-col gap-4">
      <RegistrationOverview
        totalCredits={
          data?.reduce((acc, item) => acc + (item.course?.credits || 0), 0) || 0
        }
        totalSubjects={data?.length || 0}
      />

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
            // if (item.registration_status === "canceled") return null;
            return (
              <React.Fragment key={idx}>
                <TableRowCard
                  header={
                    <CourseRowCells
                      idx={idx + 1}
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
