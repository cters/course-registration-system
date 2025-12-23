import { Course } from "@entities/course";
import { ClassType } from "@entities/course-class";

export type swapActionCtx = {
  classInfo: ClassType;
  subject: Course;
  new_class_id: number;
};
