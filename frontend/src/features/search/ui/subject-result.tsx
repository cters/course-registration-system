"use client";
import { useState } from "react";

import TableRowCard from "@shared/ui/table-row-card";
import { CourseBaseCells } from "@entities/course/ui/course-base-cells";
import { ChevronDown } from "lucide-react";
import { ClassList } from "./class-list";
import s from "./style.module.css";

export function SubjectResult() {
  const courseId = 1;
  const [open, setOpen] = useState(false);

  return (
    <TableRowCard
      header={{
        as: "tr",
        props: {
          className: s.row_toggle_header,
          children: (
            <>
              <CourseBaseCells
                course={{
                  id: 1,
                  code: "CO3002",
                  name: "Kho dữ liệu & hệ hỗ trợ quyết định",
                  credits: 3,
                }}
              />
              <td className={s.toggle_cell}>
                <div>
                  <ChevronDown className={s.chevron} />
                </div>
                <details className={s.details}>
                  <summary className={s.summary} />
                </details>
              </td>
            </>
          ),
        },
      }}
      body={{ props: { className: s.hidden } }}
    >
      <td colSpan={10}>{open ? <ClassList courseId={courseId} /> : null}</td>
    </TableRowCard>
  );
}
