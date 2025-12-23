export type RegisterClassResponse = {
  class_id: number;
  course_id: number;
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
