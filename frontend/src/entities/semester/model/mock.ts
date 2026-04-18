import type { Semester } from "./types";
// import type { RegistrationPeriod } from "@entities/period/model/types"; //check circular dependency

export const initialSemesters: Semester[] = [
  {
    id: "sem-2024-1",
    name: "Học kỳ 1",
    year: 2024,
    startDate: "2024-09-01",
    endDate: "2024-12-31",
    status: "active",
  },
  {
    id: "sem-2024-2",
    name: "Học kỳ 2",
    year: 2024,
    startDate: "2025-01-06",
    endDate: "2025-05-20",
    status: "upcoming",
  },
  {
    id: "sem-2023-3",
    name: "Học kỳ hè",
    year: 2023,
    startDate: "2024-06-10",
    endDate: "2024-08-10",
    status: "completed",
  },
];

// export const initialPeriods: RegistrationPeriod[] = [
//   {
//     id: "period-1",
//     semesterId: "sem-2024-1",
//     name: "Đợt 1 - Chính thức",
//     startDate: "2024-08-20",
//     endDate: "2024-08-27",
//     status: "closed",
//   },
//   {
//     id: "period-2",
//     semesterId: "sem-2024-1",
//     name: "Đợt 2 - Bổ sung",
//     startDate: "2024-08-29",
//     endDate: "2024-09-03",
//     status: "open",
//   },
//   {
//     id: "period-3",
//     semesterId: "sem-2024-1",
//     name: "Đợt 3 - Điều chỉnh",
//     startDate: "2024-09-05",
//     endDate: "2024-09-08",
//     status: "upcoming",
//   },
// ];
