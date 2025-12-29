import type { Class, Schedule } from "./types";
import type { ClassRaw, ScheduleRaw } from "../api/types";

// --- helpers ---
const dayOfWeekToVN = (n: number): string => {
  // cố gắng support nhiều kiểu backend:
  // - 2..8 (2=Thứ 2, 8=CN)
  // - 1..7 (1=Thứ 2, 7=CN)
  // - 0..6 (0=CN, 1=Thứ 2 ...)
  if (n === 8) return "Chủ nhật";
  if (n === 7) return "Chủ nhật";
  if (n === 0) return "Chủ nhật";

  // case 2..6 hoặc 2..7
  if (n >= 2 && n <= 6) return `Thứ ${n}`;

  // case 1..6 (1=Mon -> Thứ 2)
  if (n >= 1 && n <= 6) return `Thứ ${n + 1}`;

  // fallback
  return `Thứ ${n}`;
};

const rangeInclusive = (start: number, end: number): number[] => {
  const s = Number(start);
  const e = Number(end);
  if (!Number.isFinite(s) || !Number.isFinite(e)) return [];
  const lo = Math.min(s, e);
  const hi = Math.max(s, e);
  const out: number[] = [];
  for (let i = lo; i <= hi; i++) out.push(i);
  return out;
};

const buildRoom = (building?: string, name?: string): string => {
  const b = (building ?? "").trim();
  const n = (name ?? "").trim();
  if (b && n) return `${b}-${n}`;
  return b || n || "";
};

const parseWeeks = (weeks: string): number[] => {
  const s = (weeks ?? "").trim();
  if (!s) return [];

  const set = new Set<number>();

  for (const token of s.split("|")) {
    const t = token.trim();
    if (!t) continue;

    const n = Number(t);
    if (Number.isFinite(n)) set.add(n);
  }

  return Array.from(set).sort((a, b) => a - b);
};

// --- transforms ---
export const transformScheduleRaw = (raw: ScheduleRaw): Schedule => {
  return {
    // day: dayOfWeekToVN(raw.DayOfWeek),
    // period: rangeInclusive(raw.PeriodStart, raw.PeriodEnd),
    // room: buildRoom(raw.RoomBuilding, raw.RoomName),
    // campus: raw.Campus,
    // bt_tn: false, // backend chưa cho info BT/TN thì default false
    // weeks: parseWeeks(raw.Weeks),

    day: dayOfWeekToVN(raw.day_of_week),
    period: rangeInclusive(raw.period_start, raw.period_end),
    room: buildRoom(raw.room_building, raw.room_name),
    campus: raw.campus,
    bt_tn: false, // backend chưa cho info BT/TN thì default false
    weeks: parseWeeks(raw.weeks),
  };
};

export const transformClassRaw = (raw: ClassRaw): Class => {
  return {
    class_id: raw.class_id,

    group_class: raw.group_class,
    language: raw.language,
    practice_capacity: raw.practice_capacity,
    enrolled:
      raw.enrolled ??
      `${raw.class_enrollment} / ${
        raw.practice_capacity ?? raw.theory_capacity ?? 0
      }`,

    theory_lecturer: raw.theory_lecturer,
    practice_lecturer: raw.practice_lecturer,

    theory_capacity: raw.theory_capacity,

    schedules: (raw.schedules ?? []).map(transformScheduleRaw),
  };
};

export const transformClassRawList = (list: ClassRaw[]): Class[] => {
  return (list ?? []).map(transformClassRaw);
};
