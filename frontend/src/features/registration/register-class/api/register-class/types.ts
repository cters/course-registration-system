export type RegisterClassResponse = {
  class_id: string;
  course_id: string;
  status: string;
};

export type RegisterClassReq = {
  class_id: number;
  course_id: number;
  group_class: string;
  has_schedules: true;
  period_id: number;
  registration_date: string;
  student_id: string;
};

export type RegisterClassInput = Omit<
  RegisterClassReq,
  "student_id" | "registration_date"
> & {
  subject_code: string;
  subject_name: string;

  group_class: string;
};
