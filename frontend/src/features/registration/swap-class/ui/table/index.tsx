"use client";

import * as React from "react";

import { ClassType, useGetClassesByCourseId } from "@entities/course-class";
import { Course } from "@entities/course";

import { SwapClassInput } from "../../model/use-swap-class";
import { SwapClassTableView } from "./table";
// import { SwapClassDialogView } from "../swap-class-dialog/swap-class-dialog-view";

type Props = {
  action?: React.ReactNode | ((row: SwapClassInput) => React.ReactNode);
  classInfo: ClassType;
  subject: Course;
};

// export function SwapClassTable({ action, classInfo, subject }: Props) {
//   const { data, error, isLoading } = useGetClassesByCourseId(
//     Number(subject.id),
//   );
//   const renderAction = React.useCallback(
//     (row: SwapClassInput) => {
//       if (!action) return null;
//       return typeof action === "function" ? action(row) : action;
//     },
//     [action],
//   );
//   if (error) {
//     return <div>Error loading classes</div>;
//   }
//   return (
//     <div className="w-full">
//       <TableElement className={styles.table}>
//         <ColGroup
//           widths={[
//             "8%", // Group
//             "8%", // ĐK/Sĩ số
//             "6%", // Thứ
//             "16%", // Tiết
//             "6%", // Phòng
//             "6%", //CS
//             `32%`, // Lịch học theo tuần
//             "4%",
//           ]}
//         />
//         <TableHead
//           columns={[
//             "Nhóm Lớp",
//             "ĐK/Sĩ số",
//             "Thứ",
//             "Tiết",
//             "Phòng",
//             "CS",
//             "Lịch học theo tuần",
//             "#",
//           ]}
//           //   colored={coloredHeader}
//           //   className={styles.colored}
//         />
//         {// [1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 3, 3, 5, 6, 3, 3, 5, 3, 2, 1]
//         data?.map((item, idx) => {
//           return (
//             <tbody className={styles.class} key={idx}>
//               <tr>
//                 <td rowSpan={2} className="align-top! p-0">
//                   <IdChip text={item.group_class} />
//                 </td>
//                 <td rowSpan={2} className="align-top! p-0">
//                   L02
//                 </td>
//                 <td
//                   className="whitespace-normal wrap-break-word"
//                   data-label="Thứ"
//                 >
//                   {item.schedules[0].day}
//                 </td>
//                 <td data-label="Tiết">
//                   {item.schedules[0].period.join("|\u200B")}
//                 </td>
//                 <td data-label="Phòng">{item.schedules[0].room}</td>
//                 <td data-label="CS">{item.schedules[0].campus}</td>
//                 <td
//                   className="whitespace-normal wrap-break-word"
//                   data-label="Tuần"
//                 >
//                   {item.schedules[0].weeks.join("|\u200B")}
//                 </td>
//                 <td rowSpan={2} className="align-top! p-0 text-center">
//                   {renderAction({
//                     subject_code: subject.code,
//                     subject_name: subject.name,
//                     new_class_id: item.class_id,
//                     new_group_class: item.group_class,
//                     group_class: classInfo.group_class,
//                   })}
//                 </td>
//               </tr>
//               {item.schedules.map((sch, schIdx) => {
//                 if (schIdx < 0) return null;
//                 return (
//                   <tr className="border-t-2 border-black/5" key={schIdx}>
//                     <td data-label="Thứ">{sch.day}</td>
//                     <td data-label="Tiết">{sch.period.join("|\u200B")}</td>
//                     <td data-label="Phòng">{sch.room}</td>
//                     <td data-label="CS">{sch.campus}</td>
//                     <td
//                       className="whitespace-normal wrap-break-word"
//                       data-label="Tuần"
//                     >
//                       {sch.weeks.join("|\u200B")}
//                     </td>
//                   </tr>
//                 );
//               })}
//             </tbody>
//           );
//         })}
//       </TableElement>
//     </div>
//   );
// }

// --- SMART TABLE: Lo việc fetch data ---
// Component này dùng để chạy trong App thật
export function SwapClassTable(props: Props) {
  const { data, error, isLoading } = useGetClassesByCourseId(
    Number(props.subject.id),
  );

  console.log("SwapClassTable data", { data, error, isLoading });
  return (
    <SwapClassTableView
      {...props}
      data={data}
      isLoading={isLoading}
      error={error}
    />
  );
}
