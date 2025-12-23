// export function StatusChip({
//   status,
// }: {
//   status: "open" | "closed" | "pending";
// }) {
//   let bgColor = "";
//   let textColor = "";
//   let text = "";
//   switch (status) {
//     case "open":
//       bgColor = "bg-green-100";
//       textColor = "text-green-800";
//       text = "Đang mở";
//       break;
//     case "closed":
//       bgColor = "bg-red-100";
//       textColor = "text-red-800";
//       text = "Đã đóng";
//       break;
//     case "pending":
//       bgColor = "bg-yellow-100";
//       textColor = "text-yellow-800";
//       text = "Sắp mở";
//       break;
//   }
//   return (
//     <span
//       className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${bgColor} ${textColor}`}
//     >
//       {text}
//     </span>
//   );
// }

import { Chip } from "./chip";

export function StatusChip({
  status,
}: {
  status: "open" | "closed" | "pending";
}) {
  return (
    <Chip variant="status" status={status} size={"sm"}>
      {status}
    </Chip>
  );
}
