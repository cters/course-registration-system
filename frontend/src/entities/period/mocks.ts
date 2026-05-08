import type { PeriodDTO, RegistrationPeriod } from "./model/types";

export const MOCK_PERIODS_RAW: PeriodDTO[] = [
  {
    period_id: 1,
    period_name: "ĐK học phần",
    period_description: "Mock data",
    is_active: true,
    semester_code: "HK1_2025",
    semester_id: 20251,
    semester_name: "Học kỳ 1 - 2025",
    start_date: "2025-12-01 08:00",
    end_date: "2025-12-10 23:59",
  },
];

export const initialPeriods: RegistrationPeriod[] = [
  {
    id: "period-1",
    semesterId: "sem-2024-1",
    name: "Đợt 1 - Chính thức",
    startDate: "2024-08-20",
    endDate: "2024-08-27",
    status: "closed",
  },
  {
    id: "period-2",
    semesterId: "sem-2024-1",
    name: "Đợt 2 - Bổ sung",
    startDate: "2024-08-29",
    endDate: "2024-09-03",
    status: "open",
  },
  {
    id: "period-3",
    semesterId: "sem-2024-1",
    name: "Đợt 3 - Điều chỉnh",
    startDate: "2024-09-05",
    endDate: "2024-09-08",
    status: "upcoming",
  },
  {
    id: "period-4",
    semesterId: "sem-2024-2",
    name: "Đợt 1 - HK2",
    startDate: "2024-12-20",
    endDate: "2024-12-28",
    status: "upcoming",
  },
];
