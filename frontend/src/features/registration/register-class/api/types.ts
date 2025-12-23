export type RegisterClassResponse = {
  class_id: string;
  course_id: string;
  status: string;
};

export type RegisterClassReq = {
  class_id: string;
  course_id: string;
  group_class: string;
  has_schedules: true;
  period_id: string;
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
