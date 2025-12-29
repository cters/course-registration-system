import { ClassType } from "@entities/course-class";

export type RegistrationClassesReq = {
  studentID: string;
  periodID: string;
};

export type ScheduleRaw = {
  campus: string;
  day_of_week: number;
  period_end: number;
  period_start: number;
  room_building: string;
  room_id: number;
  room_name: string;
  schedule_id: number;
  weeks: string;
};

export type RegistrationClassRaw = Omit<ClassType, "schedules"> & {
  schedules: ScheduleRaw[];

  subject_code: string;
  subject_name: string;

  current_enrollment: number;

  course_id: number;

  registration_status: string;
  IsActive: boolean;
};
