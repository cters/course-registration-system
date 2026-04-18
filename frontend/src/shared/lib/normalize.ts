export const toSafeString = (value: unknown, fallback = ""): string => {
  if (typeof value === "string") return value.trim();
  if (value == null) return fallback;
  return String(value).trim();
};

export const toSafeNumber = (value: unknown, fallback = 0): number => {
  if (typeof value === "number" && Number.isFinite(value)) return value;
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};
