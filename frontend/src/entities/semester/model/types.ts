export type SemesterStatus = "upcoming" | "active" | "completed";

export type Semester = {
  id: string;
  name: string;
  year: number;
  startDate: string;
  endDate: string;
  status: SemesterStatus;
};
