import { Block } from "../../model/timetable";

export function buildBlockMap(blocks: Block[]) {
  const map = new Map<
    string,
    { block: Block[]; start: number; span: number; numCols: number }[]
  >();
  for (const b of blocks) {
    if (map.has(`${b.dayIndex}`)) {
      let current = map.get(`${b.dayIndex}`);
      for (const item of current!) {
        if (item.start === b.startPeriod && item.span === b.span) {
          item.block.push(b);
          current = undefined;
          break;
        } else if (
          item.start + item.span - 1 >= b.startPeriod &&
          item.start <= b.startPeriod
        ) {
          if (b.startPeriod + b.span <= item.start + item.span) {
            item.block.push(b);
            current = undefined;
            break;
          } else {
            item.span = b.startPeriod + b.span - item.start;
            item.block.push(b);
            current = undefined;
            break;
          }
        }
      }
      current?.push({
        block: [b],
        start: b.startPeriod,
        span: b.span,
        numCols: 1,
      });
      continue;
    }
    map.set(`${b.dayIndex}`, [
      {
        block: [b],
        start: b.startPeriod,
        span: b.span,
        numCols: 1,
      },
    ]);
  }
  return map;
}

export function getMaxCol(blocks: Block[], start: number, span: number) {
  const end = start + span; // exclusive
  const events: Array<{ t: number; d: number }> = [];

  for (const b of blocks) {
    const s = b.startPeriod;
    const e = b.startPeriod + b.span; // exclusive

    // chỉ xét phần giao với cluster [start, end)
    const ss = Math.max(s, start);
    const ee = Math.min(e, end);
    if (ss >= ee) continue;

    events.push({ t: ss, d: +1 });
    events.push({ t: ee, d: -1 });
  }

  // end (-1) trước start (+1) nếu cùng t để end==start không tính overlap
  events.sort((a, b) => a.t - b.t || a.d - b.d);

  let cur = 0;
  let mx = 0;
  for (const ev of events) {
    cur += ev.d;
    if (cur > mx) mx = cur;
  }
  return mx;
}
