// "use client";

// import { useMemo, useState } from "react";
// import { useRouter } from "next/navigation";
// import { Empty } from "antd";

// import type { ClassSection } from "@entities/course-class";
// import { initialClasses } from "@entities/course-class/mock";
// import { initialBuildings, initialRooms } from "@entities/facility";
// import { initialPeriods } from "@entities/period/mocks";

// import { PeriodSubjectBrowser } from "@features/manage-semesters/ui/period-subject-browser";

// type Props = {
//   periodId: string;
// };

// const PeriodDetail = ({ periodId }: Props) => {
//   const router = useRouter();
//   const [classes, setClasses] = useState<ClassSection[]>(initialClasses);

//   const period = useMemo(
//     () => initialPeriods.find((item) => item.id === periodId) ?? null,
//     [periodId],
//   );

//   const rooms = useMemo(
//     () =>
//       initialRooms.map((room) => {
//         const building = initialBuildings.find((b) => b.id === room.buildingId);

//         return {
//           id: room.id,
//           name: room.name,
//           buildingId: room.buildingId,
//           buildingName: building?.name ?? "Chưa rõ tòa",
//           floor: room.floor,
//           capacity: room.capacity,
//         };
//       }),
//     [],
//   );

//   const handleBack = () => {
//     router.push(`/admin/semesters`);
//   };

//   const handleUpdateClassMeetingRoom = (
//     classId: string,
//     meetingId: string,
//     roomId: string,
//   ) => {
//     setClasses((prev) =>
//       prev.map((item) => {
//         if (item.id !== classId) return item;

//         if (item.meetings && item.meetings.length > 0) {
//           return {
//             ...item,
//             meetings: item.meetings.map((meeting) =>
//               meeting.id === meetingId ? { ...meeting, roomId } : meeting,
//             ),
//           };
//         }

//         // fallback cho data cũ
//         return {
//           ...item,
//           roomId,
//         };
//       }),
//     );
//   };

//   if (!period) {
//     return (
//       <div className="rounded-2xl border border-(--seg-border) bg-(--seg-bg) p-6 shadow-sm">
//         <Empty description="Không tìm thấy đợt đăng ký" />
//       </div>
//     );
//   }

//   return (
//     <PeriodSubjectBrowser
//       period={period}
//       classes={classes}
//       rooms={rooms}
//       onBack={handleBack}
//       onUpdateClassMeetingRoom={handleUpdateClassMeetingRoom}
//     />
//   );
// };

// export default PeriodDetail;
