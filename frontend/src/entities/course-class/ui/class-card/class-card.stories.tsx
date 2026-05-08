// "use client";

// import type { Meta, StoryObj } from "@storybook/nextjs-vite";
// import { ClassCard } from "./"; // Điều chỉnh đường dẫn
// import { ColumnDef } from "@shared/ui/table";
// import { Class, Schedule } from "../../model/types";
// import { Button } from "@shared/ui/button";

// const meta: Meta<typeof ClassCard> = {
//   //   title: "Entities/CourseClass/ClassCard",
//   component: ClassCard,
//   tags: ["autodocs"],
//   decorators: [
//     (Story) => (
//       <div className="p-6 bg-slate-50 min-h-[400px]">
//         <table className="w-full border-separate border-spacing-y-2">
//           <tbody>
//             <Story />
//           </tbody>
//         </table>
//       </div>
//     ),
//   ],
// };

// export default meta;
// type Story = StoryObj<typeof ClassCard>;

// /**
//  * MOCK DATA COLUMNS (Phần header của Card)
//  */
// const classColumns: ColumnDef<Class>[] = [
//   {
//     key: "group_class" as any,
//     label: "Nhóm lớp",
//     className: "font-bold text-blue-700 w-[15%]",
//     render: (value) => (
//       <span className="bg-blue-100 px-2 py-1 rounded text-xs">{value}</span>
//     ),
//   },
//   {
//     key: "enrollment" as any,
//     label: "ĐK/Sĩ số",
//     className: "w-[15%]",
//     render: (_, data: any) => `${data.enrolled ?? 0}/${data.capacity ?? 0}`,
//   },
//   {
//     key: "teacher" as any,
//     label: "Giảng viên",
//     className: "w-[40%]",
//   },
//   {
//     key: "actions" as any, // Key ảo cho hành động
//     label: "Thao tác",
//     className: "text-right w-[30%]",
//     render: () => (
//       <Button size="sm" variant="primary">
//         Chọn nhóm này
//       </Button>
//     ),
//   },
// ];

// /**
//  * MOCK DATA SCHEDULE COLUMNS (Phần table con bên trong)
//  */
// const scheduleColumns: ColumnDef<Schedule>[] = [
//   { key: "day", label: "Thứ", width: "w-[10%]" },
//   {
//     key: "period",
//     label: "Tiết",
//     width: "w-[15%]",
//     render: (val: number[]) => val.join("-"),
//   },
//   { key: "room", label: "Phòng", width: "w-[15%]" },
//   { key: "campus", label: "Cơ sở", width: "w-[10%]" },
//   {
//     key: "weeks",
//     label: "Tuần học",
//     width: "w-[50%]",
//     render: (val: number[]) => (
//       <div className="flex flex-wrap gap-1">
//         {val.map((w) => (
//           <span key={w} className="text-[10px] border px-1 italic">
//             {w}
//           </span>
//         ))}
//       </div>
//     ),
//   },
// ];

// /**
//  * MOCK DATA OBJECT
//  */
// const mockClassData: Class = {
//   id: "class-01",
//   group_class: "L03",
//   teacher: "TS. Nguyễn Văn A",
//   enrolled: 45,
//   capacity: 50,
//   schedules: [
//     {
//       day: "Thứ 2",
//       period: [1, 2, 3],
//       room: "A1-202",
//       campus: "CS1",
//       weeks: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10],
//     },
//     {
//       day: "Thứ 5",
//       period: [6, 7],
//       room: "B4-505",
//       campus: "CS1",
//       weeks: [1, 2, 3, 4, 5],
//     },
//   ],
// } as any;

// export const Default: Story = {
//   args: {
//     data: mockClassData,
//     columns: classColumns,
//     schedules: scheduleColumns,
//   },
// };

// export const FullClass: Story = {
//   args: {
//     ...Default.args,
//     data: {
//       ...mockClassData,
//       group_class: "L05",
//       enrolled: 50,
//       capacity: 50,
//     } as any,
//   },
// };

// export const NoSchedule: Story = {
//   args: {
//     ...Default.args,
//     data: {
//       ...mockClassData,
//       schedules: [],
//     } as any,
//   },
// };

// "use client";

// import type { Meta, StoryObj } from "@storybook/nextjs-vite";
// import { ClassCard } from "./";
// import { ColumnDef } from "@shared/ui/table";
// import { Class, Schedule } from "../../model/types";
// import { Button } from "@shared/ui/button";
// import { useTranslations } from "next-intl";

// const meta: Meta<typeof ClassCard> = {
//   title: "Entities/CourseClass/ClassCard",
//   component: ClassCard,
//   tags: ["autodocs"],
//   decorators: [
//     (Story) => (
//       <div className="p-6 bg-slate-50 min-h-[400px]">
//         <table className="w-full border-separate border-spacing-y-2">
//           <tbody>
//             <Story />
//           </tbody>
//         </table>
//       </div>
//     ),
//   ],
// };

// export default meta;
// type Story = StoryObj<typeof ClassCard>;

// /**
//  * Component Wrapper để lấy t() từ next-intl và map vào columns
//  */
// const ClassCardWithI18n = (props: any) => {
//   const t = useTranslations();

//   // Map label cho Class Columns
//   const translatedClassColumns: ColumnDef<Class>[] = [
//     {
//       key: "group_class" as any,
//       label: t("classInfo.group_class"), // Lấy từ i18n
//       className: "font-bold text-blue-700 w-[15%]",
//       render: (value) => (
//         <span className="bg-blue-100 px-2 py-1 rounded text-xs">{value}</span>
//       ),
//     },
//     {
//       key: "enrollment" as any,
//       label: t("classInfo.enrollment"), // Lấy từ i18n
//       className: "w-[15%]",
//       render: (_, data: any) => `${data.enrolled ?? 0}/${data.capacity ?? 0}`,
//     },
//     {
//       key: "teacher" as any,
//       label: t("classInfo.teacher"), // Lấy từ i18n
//       className: "w-[40%]",
//     },
//     {
//       key: "actions" as any,
//       label: "#",
//       className: "text-right w-[30%]",
//       render: () => <Button size="sm">Chọn</Button>,
//     },
//   ];

//   // Map label cho Schedule Columns
//   const translatedScheduleColumns: ColumnDef<Schedule>[] = [
//     {
//       key: "day",
//       label: t("schedule.day"),
//       width: "w-[10%]",
//       // Giả sử dữ liệu trả về là số (1-7), ta map sang Thứ 2...
//       render: (val: any) => t(`schedule.days.${val}`),
//     },
//     { key: "period", label: t("schedule.period"), width: "w-[15%]" },
//     { key: "room", label: t("schedule.room"), width: "w-[15%]" },
//     { key: "weeks", label: t("schedule.weeks"), width: "w-[60%]" },
//   ];

//   return (
//     <ClassCard
//       {...props}
//       columns={translatedClassColumns}
//       schedules={translatedScheduleColumns}
//     />
//   );
// };

// const mockClassData: Class = {
//   id: "class-01",
//   group_class: "L03",
//   teacher: "TS. Nguyễn Văn A",
//   enrolled: 45,
//   capacity: 50,
//   schedules: [
//     { day: "mon", period: "1-3", room: "A1.202", weeks: "123456789" },
//     { day: "thu", period: "6-7", room: "B4.505", weeks: "12345" },
//   ],
// } as any;

// export const Default: Story = {
//   render: (args) => <ClassCardWithI18n {...args} />,
//   args: {
//     data: mockClassData,
//   },
// };

"use client";

import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import React from "react";
import { useTranslations } from "next-intl";

import { ClassCard } from ".";
import { Button } from "@shared/ui/button";
import { BASE_CLASS_COLUMNS, getScheduleColumns } from "@entities/course-class";

const meta: Meta<typeof ClassCard> = {
  title: "Entities/CourseClass/ClassCard",
  component: ClassCard,
  tags: ["autodocs"],
  decorators: [
    (Story) => (
      <div className="p-6 bg-slate-50 min-h-[400px]">
        <table className="w-full border-separate border-spacing-y-2">
          <tbody>
            <Story />
          </tbody>
        </table>
      </div>
    ),
  ],
};

export default meta;
type Story = StoryObj<typeof ClassCard>;

const ClassCardWithI18n = (props: any) => {
  const t = useTranslations();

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
        className: "text-right",
        render: () => <Button size="sm">Chọn</Button>,
      },
    ],
    [t],
  );

  const scheduleColumns = React.useMemo(
    () =>
      getScheduleColumns((key) => t(`schedule.days.${key}`)).map(
        ({ labelKey, ...col }) => ({
          ...col,
          label: t(`schedule.${labelKey}`),
          labelKey,
        }),
      ),
    [t],
  );

  console.log("scheduleColumns", scheduleColumns);

  return (
    <ClassCard {...props} columns={classColumns} schedules={scheduleColumns} />
  );
};

const mockClassData = {
  class_id: "1",
  group_class: "L03",
  language: "VI",
  theory_group: "LT01",
  theory_lecturer: "TS. Nguyễn Văn A",
  practice_group: "BT01",
  practice_lecturer: "ThS. Trần Thị B",
  practice_capacity: 30,
  theory_capacity: 50,
  enrolled: "45",
  schedules: [
    {
      day_of_week: 2,
      period: [1, 2, 3],
      room: "A1.202",
      campus: "CS1",
      bt_tn: false,
      weeks: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10],
    },
    {
      day_of_week: 5,
      period: [6, 7],
      room: "B4.505",
      campus: "CS2",
      bt_tn: true,
      weeks: [1, 2, 3, 4, 5],
    },
  ],
};

export const Default: Story = {
  render: (args) => <ClassCardWithI18n {...args} />,
  args: {
    data: mockClassData,
  },
};
