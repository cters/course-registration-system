import { range } from "@shared/lib/number/range";

/**
 * Accepts:
 * - List: "1,2,3" | "1; 2 3" | "35|36|37" (pipes as separators)
 * - Range: "1|5" (token with exactly 2 numbers) or "1-5"
 * - Mixed: "1|5,7,9-12"
 */
export const parseWeeks = (input?: string | null): number[] => {
  if (!input) return [];

  const cleaned = input.trim();
  if (!cleaned) return [];

  const tokens = cleaned
    .split(/[,\s;]+/g)
    .map((t) => t.trim())
    .filter(Boolean);

  const set = new Set<number>();

  for (const tok of tokens) {
    let m = tok.match(/^(\d+)\|(\d+)$/);
    if (m) {
      const a = Number(m[1]);
      const b = Number(m[2]);
      for (const w of range(a, b)) set.add(w);
      continue;
    }

    m = tok.match(/^(\d+)-(\d+)$/);
    if (m) {
      const a = Number(m[1]);
      const b = Number(m[2]);
      for (const w of range(a, b)) set.add(w);
      continue;
    }

    if (tok.includes("|")) {
      for (const part of tok
        .split("|")
        .map((p) => p.trim())
        .filter(Boolean)) {
        const n = Number(part);
        if (Number.isFinite(n)) set.add(n);
      }
      continue;
    }

    const n = Number(tok);
    if (Number.isFinite(n)) set.add(n);
  }

  return Array.from(set).sort((x, y) => x - y);
};
