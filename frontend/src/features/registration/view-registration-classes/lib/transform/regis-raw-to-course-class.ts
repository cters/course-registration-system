import type { ClassType, ScheduleType } from "@entities/course-class";
import type { Course } from "@entities/course";
import type { RegistrationClassRaw, ScheduleRaw } from "../../api/types";
import type { SubjectItem } from "../../model/types";

const dayOfWeekToLabel = (dow: number): string => {
  const map: Record<number, string> = {
    2: "Thứ 2",
    3: "Thứ 3",
    4: "Thứ 4",
    5: "Thứ 5",
    6: "Thứ 6",
    7: "Thứ 7",
    8: "Chủ nhật",
    0: "Chủ nhật",
  };
  return map[dow] ?? `Thứ ${dow}`;
};

const range = (a: number, b: number): number[] => {
  const start = Math.min(a, b);
  const end = Math.max(a, b);
  const out: number[] = [];
  for (let i = start; i <= end; i++) out.push(i);
  return out;
};

const parseWeeks = (input: string): number[] => {
  if (!input) return [];
  const cleaned = input.replace(/\s+/g, "");
  const parts = cleaned.split(",").filter(Boolean);

  const set = new Set<number>();
  for (const p of parts) {
    if (p.includes("|")) {
      const [l, r] = p.split("|").map(Number);
      if (Number.isFinite(l) && Number.isFinite(r)) {
        for (const w of range(l, r)) set.add(w);
      }
    } else {
      const n = Number(p);
      if (Number.isFinite(n)) set.add(n);
    }
  }
  return Array.from(set).sort((x, y) => x - y);
};

const mapScheduleRawToSchedule = (s: ScheduleRaw): ScheduleType => {
  const room = `${s.room_building ?? ""}${s.room_building ? "-" : ""}${
    s.room_name
  }`;

  return {
    day: dayOfWeekToLabel(s.day_of_week),
    period: range(s.period_start, s.period_end),
    room: room,
    campus: s.campus,
    bt_tn: false,
    weeks: parseWeeks(s.weeks),
  };
};

/**
 * 1 RegistrationClassRaw (row) -> 1 SubjectItem
 * course.id = rowIndex + 1 (theo index như bạn muốn)
 */
export const mapRegisClassRowsToCourseClass = (
  rows: RegistrationClassRaw[],
  opts?: {
    creditsBySubjectCode?: Record<string, number>;
  }
): SubjectItem[] => {
  return rows.map((r, idx) => {
    const { subject_code, subject_name, schedules, ...classRest } = r;

    const course: Course = {
      id: r.course_id.toString(),
      code: subject_code ?? "CODE_UNKNOWN",
      name: subject_name,
      credits: opts?.creditsBySubjectCode?.[subject_code] ?? 0,
    };

    const class_info: ClassType = {
      ...classRest,
      enrolled: `${classRest.current_enrollment} / ${classRest.practice_capacity}`,
      schedules: Array.isArray(schedules)
        ? schedules.map(mapScheduleRawToSchedule)
        : [],
    };

    return {
      course,
      class_info,
      IsActive: r.IsActive,
      registration_status: r.registration_status,
    };
  });
};
