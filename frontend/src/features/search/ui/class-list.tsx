import React from "react";
import { ColGroup, TableElement, TableHead } from "@shared/ui/table";
import { Button } from "@shared/ui/button";
import { Check } from "lucide-react";
import { ClassCard } from "@entities/course-class/ui/class-card";
import { BASE_CLASS_COLUMNS, SCHEDULE_COLUMNS } from "@entities/course-class";

export function ClassList({ courseId }: { courseId: number }) {
  const classColumns = [
    ...BASE_CLASS_COLUMNS,
    {
      key: "actions",
      label: "#",
      render: (value: any) => {
        if (value !== undefined) {
          return (
            <>
              <Check className="text-primary" />
              <Button variant="transparent" size="sm">
                Đăng ký
              </Button>
            </>
          );
        }
        return <Button size="sm">Đăng ký</Button>;
      },
    },
  ];

  // const schecduleColumns = [
  //   {
  //     key: "day",
  //     label: "Thứ",
  //     width: "w-[15%]",
  //   },
  //   { key: "period", label: "Tiết", width: "w-[18%]" },
  //   { key: "room", label: "Phòng", width: "w-[12%]" },
  //   { key: "campus", label: "CS", width: "w-[8%]" },
  //   { key: "type", label: "BT/TN", width: "w-[10%]" },
  //   { key: "weeks", label: "Tuần học", width: "w-[37%]" },
  // ];

  const data = [
    {
      group: "L01_L02",
      enrolled: "30/50",
      language: "V",
      lectureGroup: "L01",
      lecturer: "Nguyễn Văn A",
      exerciseGroup: "L02",
      exerciseLecturer: "Trần Thị B",
      lectureCapacity: "50",
      actions: true,
    },
    {
      group: "L01_L02",
      enrolled: "30/50",
      language: "V",
      lectureGroup: "L01",
      lecturer: "Nguyễn Văn A",
      exerciseGroup: "L02",
      exerciseLecturer: "Trần Thị B",
      lectureCapacity: "50",
    },
  ];
  return (
    <TableElement responsive className="border-spacing-x-2" size={"md"}>
      <ColGroup
        widths={[
          "w-[10%]",
          "w-[9%]",
          "w-[9%]",
          "w-[10.5%]",
          "w-[17%]",
          "w-[10.5%]",
          "w-[17%]",
          "w-[8.5%]",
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
        {data.map((item, index) => (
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
