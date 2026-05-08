import React from "react";
import { Check } from "lucide-react";
import { useTranslations } from "next-intl";

import { ColGroup, TableElement, TableHead } from "@shared/ui/table";

import {
  BASE_CLASS_COLUMNS,
  getScheduleColumns,
  useGetClassesByCourseId,
  ClassCard,
} from "@entities/course-class";
import { useRegistrationStore } from "@entities/registration";
import { RegisterCourseButton } from "../register-class/button";
import { usePeriod } from "@entities/period";

export function ClassList({
  courseId,
  subject_code,
  subject_name,
}: {
  courseId: number;
  subject_code: string;
  subject_name: string;
}) {
  const t = useTranslations();
  const period = usePeriod();
  const {
    data: classes,
    isLoading,
    isError,
  } = useGetClassesByCourseId(courseId);

  const { classes: registeredClasses } = useRegistrationStore();

  const isRegistered = React.useCallback(
    (classId: number) =>
      registeredClasses.some(
        (x) => x.course_id === courseId && x.class_id === classId,
      ),
    [registeredClasses, courseId],
  );

  const classColumns = React.useMemo(
    () => [
      ...BASE_CLASS_COLUMNS.map(({ labelKey, ...col }) => ({
        ...col,
        label: t(`classInfo.${labelKey}`),
        labelKey,
      })),
      {
        key: "actions",
        label: "#",
        render: (_: unknown, row: any) => {
          const classId = Number(row.class_id ?? row.classId); // tuỳ naming của row
          const checked = Number.isFinite(classId) && isRegistered(classId);

          if (!period?.is_active) return;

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
    [isRegistered],
  );

  const scheduleColumns = React.useMemo(() => {
    // Lấy danh sách cột thô và dịch label dựa trên labelKey
    return getScheduleColumns((key) => t(`schedule.days.${key}`)).map(
      (col) => ({
        ...col,
        label: t(`schedule.${col.labelKey}`), // Dịch tiêu đề cột (Thứ, Tiết, Phòng...)
      }),
    );
  }, [t]);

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
              schedules={scheduleColumns}
              data={item}
            />
          </React.Fragment>
        ))}
      </tbody>
    </TableElement>
  );
}
