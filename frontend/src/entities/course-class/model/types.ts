export type ClassBrief = {
  classID: string;
  group_class: string;
};

export type Class = {
  class_id: string;

  group_class: string;
  language: string;
  practice_capacity: number;
  enrolled: string;

  // theoryGroup: string;
  theory_lecturer: string;
  // practiceGroup: string;
  practice_lecturer: string;

  theory_capacity: number;

  schedules: Schedule[];
};

export type Schedule = {
  day: string; // "Thứ 2"
  period: number[]; // ["Tiết 1"]
  room: string;
  campus: string; // "CS1"
  bt_tn: boolean; // bài tập
  weeks: number[];
};

export type ScheduleType = {
  day: string; // "Thứ 2"
  period: number[]; // ["Tiết 1"]
  room: string;
  campus: string; // "CS1"
  bt_tn: boolean; // bài tập
  weeks: number[]; // [1, 2, 3]
};

export type ClassType = {
  group: string; // "DHKTPM01"
  lt_class: string; // "LT01"
  lt_lecturer: string; // "Nguyễn Văn A"
  bt_class?: string; // "BT01"
  bt_lecturer?: string; // "Trần Thị B"

  lt_capacity: number; // 50
  enrolled: number; // 45
  language: string; // "Tiếng Việt"
  schedules: ScheduleType[];
};
