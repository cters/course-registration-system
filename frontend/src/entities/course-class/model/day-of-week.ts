export type DayKey = "mon" | "tue" | "wed" | "thu" | "fri" | "sat" | "sun";

export function dayKeyFromIso(n: number): DayKey {
  switch (n) {
    case 1:
      return "mon";
    case 2:
      return "tue";
    case 3:
      return "wed";
    case 4:
      return "thu";
    case 5:
      return "fri";
    case 6:
      return "sat";
    case 7:
      return "sun";
    default:
      return "mon";
  }
}

export function dayKeyFromJs(n: number): DayKey {
  switch (n) {
    case 0:
      return "sun";
    case 1:
      return "mon";
    case 2:
      return "tue";
    case 3:
      return "wed";
    case 4:
      return "thu";
    case 5:
      return "fri";
    case 6:
      return "sat";
    default:
      return "mon";
  }
}
