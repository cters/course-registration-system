import { type SubjectItem } from "@entities/registration";

export function getWeekRange(subjects: SubjectItem[]) {
  let min = Infinity;
  let max = -Infinity;

  const classes = subjects.map((s) => s.class_info);

  for (const c of classes) {
    for (const s of c.schedules) {
      const weeks = s.weeks;
      if (weeks.length === 0) continue;
      min = Math.min(min, weeks[0]);
      max = Math.max(max, weeks[weeks.length - 1]);
    }
  }

  if (!Number.isFinite(min) || !Number.isFinite(max)) {
    return { min: 1, max: 15 }; // fallback
  }
  return { min, max };
}
