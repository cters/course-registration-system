"use client";

import { useState } from "react";
import TableRowCard from "@shared/ui/table-row-card";
import { CourseBaseCells } from "@entities/course/ui/course-base-cells";
import { ChevronDown } from "lucide-react";
import { ClassList } from "./class-list";
import s from "./style.module.css";
import { useSearchSubject } from "../model/use-search-subject";

export function SubjectResult({ keyword }: { keyword: string }) {
  const { data: courses = [], isLoading } = useSearchSubject(keyword);

  const [openCourseId, setOpenCourseId] = useState<string | null>(null);

  if (isLoading) return null; // hoặc loading row

  return (
    <table className="max-md:block max-md:w-full">
      <colgroup>
        <col className="w-px" />
        <col />
        <col />
        <col />
        <col className="w-[20%] max-md:w-[17%]" />
        <col className="w-[13%]" />
      </colgroup>
      <tbody className="max-md:block max-md:w-full">
        {courses.map((course) => {
          const isOpen = openCourseId === course.id;

          return (
            <TableRowCard
              key={course.id}
              header={{
                as: "tr",
                props: {
                  className: s.row_toggle_header,
                  onClick: () =>
                    setOpenCourseId((prev) =>
                      prev === course.id ? null : course.id
                    ),
                  children: (
                    <>
                      <CourseBaseCells course={course} />

                      <td className={s.toggle_cell}>
                        <div>
                          <ChevronDown
                            className={
                              isOpen
                                ? `${s.chevron} ${s.chevron_open}`
                                : s.chevron
                            }
                          />
                        </div>

                        {/* nếu bạn muốn dùng details/summary làm UI thì giữ,
                          còn không thì bỏ cũng được */}
                        <details className={s.details} open={isOpen}>
                          <summary className={s.summary} />
                        </details>
                      </td>
                    </>
                  ),
                },
              }}
              body={{ props: { className: isOpen ? "" : s.hidden } }}
            >
              <td colSpan={10}>
                {isOpen ? <ClassList courseId={course.id} /> : null}
              </td>
            </TableRowCard>
          );
        })}
      </tbody>
    </table>
  );
}
