import React from "react";
import { ColGroup, TableElement, TableHead } from "@shared/ui/table";
import { Button } from "@shared/ui/button";
import { Check } from "lucide-react";
import { ClassCard } from "@entities/course-class/ui/class-card";
import {
  BASE_CLASS_COLUMNS,
  SCHEDULE_COLUMNS,
  useGetClassesByCourseId,
} from "@entities/course-class";
import { useRegisteredClasses } from "@entities/registration/model/regis-class-context";
import { RegisterCourseButton } from "../register-class/button";

export function ClassList({
  courseId,
  subject_code,
  subject_name,
}: {
  courseId: number;
  subject_code: string;
  subject_name: string;
}) {
  const {
    data: classes,
    isLoading,
    isError,
  } = useGetClassesByCourseId(courseId);

  const { classes: registeredClasses } = useRegisteredClasses();

  const isRegistered = React.useCallback(
    (classId: number) =>
      registeredClasses.some(
        (x) => x.course_id === courseId && x.class_id === classId
      ),
    [registeredClasses, courseId]
  );

  const classColumns = React.useMemo(
    () => [
      ...BASE_CLASS_COLUMNS,
      {
        key: "actions",
        label: "#",
        render: (_: unknown, row: any) => {
          const classId = Number(row.class_id ?? row.classId); // tuỳ naming của row
          const checked = Number.isFinite(classId) && isRegistered(classId);

          return checked ? (
            <div className="flex items-center justify-end gap-2">
              <Check className="text-green-600" />
            </div>
          ) : (
            <RegisterCourseButton
              courseID={courseId}
              classID={classId}
              group_class={row.group_class ?? ""}
              subject_code={subject_code ?? ""}
              subject_name={subject_name ?? ""}
            />
          );
        },
      },
    ],
    [isRegistered]
  );

  if (isLoading) return <div>Loading classes...</div>;

  return (
    <TableElement responsive className="border-spacing-x-2" size={"md"}>
      <ColGroup
        widths={[
          "10%",
          "9%",
          "9%",
          "10.5%",
          "17%",
          "10.5%",
          "17%",
          "8.5%",
          "2%",
        ]}
      />
      <TableHead
        columns={
          classColumns.map((c) => c.label)
          //   [
          //   "Nhóm lớp",
          //   "Dk/Sĩ số",
          //   "Ngôn ngữ",
          //   "Nhóm LT",
          //   "Giảng viên",
          //   "Nhóm BT",
          //   "Giảng viên BT/TN",
          //   "Sĩ số LT",
          //   "#",
          // ]
        }
        colored
      />
      <tbody>
        {classes?.map((item, index) => (
          <React.Fragment key={index}>
            <tr>
              <td className="py-1!"></td>
            </tr>
            <ClassCard
              columns={classColumns}
              schedules={SCHEDULE_COLUMNS}
              data={item}
            />
          </React.Fragment>
        ))}
      </tbody>
    </TableElement>
  );
}
