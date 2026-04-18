import { range } from "@shared/lib/number/range";
import { toSafeString, toSafeNumber } from "@shared/lib/normalize";
import { Schedule, Class } from "../model/types";
import { ScheduleDTO, ClassDTO } from "./dtos";
import { parseWeeks } from "../lib/parse-weeks";

export const adaptScheduleDTO = (s: ScheduleDTO): Schedule => {
  const building = toSafeString(s?.room_building);
  const roomName = toSafeString(s?.room_name);
  const room =
    building && roomName
      ? `${building}-${roomName}`
      : building || roomName || "";

  const periodStart = toSafeNumber(s?.period_start, 0);
  const periodEnd = toSafeNumber(s?.period_end, 0);

  const safeStart = Math.min(periodStart, periodEnd);
  const safeEnd = Math.max(periodStart, periodEnd);

  return {
    day_of_week: toSafeNumber(s?.day_of_week, 0),
    period:
      safeStart > 0 && safeEnd > 0 && safeStart <= safeEnd
        ? range(safeStart, safeEnd)
        : [],
    room,
    campus: toSafeString(s?.campus),
    bt_tn: false,
    weeks: s?.weeks ? parseWeeks(s.weeks) : [],
  };
};

export const adaptClassDTO = (raw: ClassDTO): Class => {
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

    schedules: (raw.schedules ?? []).map(adaptScheduleDTO),
  };
};

export const adaptClassDTOList = (list: ClassDTO[]): Class[] => {
  return (list ?? []).map(adaptClassDTO);
};
