import { Course } from "@entities/course/@x/registration";
import { Class } from "@entities/course-class/@x/registration";

export type RegistrationEvent = {
  CourseID: string; // Có cái trả couseID, cái trả classID ????
  EventType: RegistrationEventType;
  Error: string;
};

export const enum RegistrationEventType {
  SWAP_CLASS = "CHANGED",
  SWAP_CLASS_FAILED = "CHANGE_FAILED",

  WITHDRAW_CLASS = "WITHDRAWN",
  WITHDRAW_CLASS_FAILED = "WITHDRAW_FAILED",

  REGISTER_CLASS = "ENROLLED",
  REGISTER_CLASS_FAILED = "ENROLL_FAILED",
}

export type SubjectItem = {
  course: Course;
  class_info: Class;
  IsActive: boolean;
  // registration_status: string;
};
