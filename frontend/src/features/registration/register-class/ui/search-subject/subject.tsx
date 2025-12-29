import { useState } from "react";

import TableRowCard from "@shared/ui/table-row-card";
import { CourseBaseCells } from "@entities/course/ui/course-base-cells";
import { ChevronDown } from "lucide-react";
import { ClassList } from "./class-list";
import { Course } from "@entities/course";
import { usePeriod } from "@entities/period";
import s from "./style.module.css";

export function Subject({ course, idx }: { course: Course; idx: number }) {
  const period = usePeriod();
  const [isOpen, setOpenCourse] = useState<boolean>(false);

  return (
    <TableRowCard
      header={{
        as: "tr",
        props: {
          className: s.row_toggle_header,
          children: (
            <>
              <CourseBaseCells course={{ ...course, id: idx.toString() }} />

              <td className={s.toggle_cell}>
                <div>
                  <ChevronDown
                    className={
                      isOpen ? `${s.chevron} ${s.chevron_open}` : s.chevron
                    }
                  />
                </div>

                {/* nếu bạn muốn dùng details/summary làm UI thì giữ,
                          còn không thì bỏ cũng được */}
                <details
                  className={s.details}
                  open={isOpen}
                  onToggle={() => setOpenCourse(!isOpen)}
                >
                  <summary className={s.summary} />
                </details>
              </td>
            </>
          ),
        },
      }}
      body={{ props: { className: isOpen ? "" : s.hidden } }}
    >
      {isOpen ? (
        <td colSpan={10}>
          <ClassList
            courseId={Number(course.id)}
            subject_code={course.code}
            subject_name={course.name}
          />
        </td>
      ) : null}
    </TableRowCard>
  );
}
