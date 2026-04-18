import type { Block } from "@entities/course-class";
import { type SubjectItem } from "@entities/registration";
import { TimetableCellDialog } from "../ui/timetable/timetable-cell-dialog";

function toSpans(periods: number[]) {
  const a = [...periods].sort((x, y) => x - y);
  const spans: Array<{ start: number; span: number }> = [];
  let i = 0;

  while (i < a.length) {
    let start = a[i];
    let end = start;
    i++;
    while (i < a.length && a[i] === end + 1) {
      end = a[i];
      i++;
    }
    spans.push({ start, span: end - start + 1 });
  }
  return spans;
}

export function classToTimetableBlocks(
  classes: SubjectItem[],
  opts?: { week?: number | "all" },
): Block[] {
  const blocks: Block[] = [];
  const selectedWeek = opts?.week ?? "all";

  for (const c of classes) {
    const class_info = c.class_info;

    for (const s of class_info.schedules) {
      if (selectedWeek !== "all" && !s.weeks.includes(selectedWeek)) continue;

      const dayIndex = s.day_of_week - 1;
      const spans = toSpans(s.period);

      for (const sp of spans) {
        blocks.push({
          key: `${class_info.class_id}:${s.day_of_week}:${sp.start}:${sp.span}:${s.room}`,
          dayIndex,
          startPeriod: sp.start,
          span: sp.span,
          content: ({ className, style } = {}) => (
            <TimetableCellDialog
              triggerClassname={className}
              triggerStyle={style}
              course={c.course}
              class_info={class_info}
              schedule={s}
            />
          ),
        });
      }
    }
  }

  return blocks.sort((a, b) => {
    if (a.dayIndex !== b.dayIndex) return a.dayIndex - b.dayIndex;
    if (a.startPeriod !== b.startPeriod) return a.startPeriod - b.startPeriod;
    return a.span - b.span;
  });
}
