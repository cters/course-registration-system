import { Class } from "../model/types";

export type ScheduleRaw = {
  DayOfWeek: number;
  PeriodStart: number;
  PeriodEnd: number;
  Weeks: string;
  Campus: string;
  RoomName: string;
  RoomBuilding: string;
};

export type ClassRaw = Omit<Class, "schedules"> & {
  schedules: ScheduleRaw[];
};
