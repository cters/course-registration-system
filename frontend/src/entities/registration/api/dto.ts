import { Class, ScheduleDTO } from "@entities/course-class/@x/registration";

export type RegistrationClassesReq = {
  studentID: string;
  periodID: string;
};

export type RegistrationClassDTO = Omit<Class, "schedules"> & {
  schedules: ScheduleDTO[];

  subject_code: string;
  subject_name: string;

  current_enrollment: number;

  course_id: number;

  registration_status: string;
  IsActive: boolean;
};
