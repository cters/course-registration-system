export const range = (a: number, b: number): number[] => {
  const start = Math.min(a, b);
  const end = Math.max(a, b);
  const out: number[] = [];
  for (let i = start; i <= end; i++) out.push(i);
  return out;
};
