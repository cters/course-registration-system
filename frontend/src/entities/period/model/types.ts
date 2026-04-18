export type PeriodDTO = {
  period_id: number;
  period_name: string;
  period_description: string;
  is_active: boolean;
  semester_code: string;
  semester_id: number;
  semester_name: string;
  start_date: string; // từ API
  end_date: string; // từ API
};

export type Period = Omit<PeriodDTO, "start_date" | "end_date"> & {
  start_date: Date; // đã parse
  end_date: Date; // đã parse
};

export type SemesterGroup = {
  semester_id: number;
  semester_code: string;
  semester_name: string;

  periods: Period[];
};

export function groupPeriodsBySemester(data: Period[]): SemesterGroup[] {
  const map = new Map<number, SemesterGroup>();

  for (const item of data) {
    let g = map.get(item.semester_id);
    if (!g) {
      g = {
        semester_id: item.semester_id,
        semester_code: item.semester_code,
        semester_name: item.semester_name,
        periods: [],
      };
      map.set(item.semester_id, g);
    }
    g.periods.push(item);
  }

  // helper: lấy timestamp an toàn (Invalid Date -> +∞ để trôi xuống cuối)
  const t = (d: Date) => {
    const n = d.getTime();
    return Number.isFinite(n) ? n : Number.POSITIVE_INFINITY;
  };

  // sort periods trong từng semester
  for (const g of map.values()) {
    g.periods.sort((a, b) => {
      const sa = t(a.start_date);
      const sb = t(b.start_date);
      if (sa !== sb) return sb - sa;

      const ea = t(a.end_date);
      const eb = t(b.end_date);
      if (ea !== eb) return eb - ea;

      return String(a.period_name ?? "").localeCompare(
        String(b.period_name ?? ""),
      );
    });
  }

  // sort các group theo mốc bắt đầu gần đây nhất (mới nhất) lên đầu
  const groups = Array.from(map.values());
  groups.sort((ga, gb) => {
    const mina = ga.periods.reduce(
      (min, p) => Math.min(min, t(p.start_date)),
      Number.POSITIVE_INFINITY,
    );
    const minb = gb.periods.reduce(
      (min, p) => Math.min(min, t(p.start_date)),
      Number.POSITIVE_INFINITY,
    );

    // đảo chiều: ngày lớn hơn (mới hơn) xếp trước
    if (mina !== minb) return minb - mina;

    const nameCmp = String(ga.semester_name ?? "").localeCompare(
      String(gb.semester_name ?? ""),
    );
    if (nameCmp) return nameCmp;

    return ga.semester_id - gb.semester_id;
  });

  return groups;
}

export type RegistrationPeriodStatus = "upcoming" | "open" | "closed";

export type RegistrationPeriod = {
  id: string;
  semesterId: string;
  name: string;
  startDate: string;
  endDate: string;
  status: RegistrationPeriodStatus;
};
