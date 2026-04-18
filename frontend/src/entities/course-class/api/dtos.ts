import { Class } from "../model/types";

export type ScheduleDTO = {
  // DayOfWeek: number;
  // PeriodStart: number;
  // PeriodEnd: number;
  // Weeks: string;
  // Campus: string;
  // RoomName: string;
  // RoomBuilding: string;
  day_of_week: number;
  period_start: number;
  period_end: number;
  weeks: string;
  campus: string;
  room_name: string;
  room_building: string;
};

export type ClassDTO = Omit<Class, "schedules"> & {
  schedules: ScheduleDTO[];
  class_enrollment: number;
};
