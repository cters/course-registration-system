import { describe, expect, it } from "vitest";
import { adaptClassDTO, adaptClassDTOList, adaptScheduleDTO } from "./mappers";

describe("adaptScheduleDTO", () => {
  it("maps valid schedule correctly", () => {
    const dto: any = {
      day_of_week: 2,
      period_start: 1,
      period_end: 3,
      room_building: "H6",
      room_name: "101",
      campus: "CS1",
      weeks: "1-3",
    };

    expect(adaptScheduleDTO(dto)).toEqual({
      day_of_week: 2,
      period: [1, 2, 3],
      room: "H6-101",
      campus: "CS1",
      bt_tn: false,
      weeks: [1, 2, 3],
    });
  });

  it("handles missing building", () => {
    const dto: any = {
      day_of_week: 2,
      period_start: 1,
      period_end: 1,
      room_building: null,
      room_name: "101",
      campus: "CS1",
      weeks: "1-3",
    };

    expect(adaptScheduleDTO(dto).room).toBe("101");
  });

  it("handles missing room name", () => {
    const dto: any = {
      day_of_week: 2,
      period_start: 1,
      period_end: 1,
      room_building: "H6",
      room_name: null,
      campus: "CS1",
      weeks: "1-3",
    };

    expect(adaptScheduleDTO(dto).room).toBe("H6");
  });

  it("returns empty period when period is invalid", () => {
    const dto: any = {
      day_of_week: 2,
      period_start: null,
      period_end: null,
      room_building: "H6",
      room_name: "101",
      campus: "CS1",
      weeks: "1-3",
    };

    expect(adaptScheduleDTO(dto).period).toEqual([]);
  });

  it("swaps period_start and period_end if reversed", () => {
    const dto: any = {
      day_of_week: 2,
      period_start: 5,
      period_end: 3,
      room_building: "H6",
      room_name: "101",
      campus: "CS1",
      weeks: "1-3",
    };

    expect(adaptScheduleDTO(dto).period).toEqual([3, 4, 5]);
  });

  it("returns empty weeks when weeks is missing", () => {
    const dto: any = {
      day_of_week: 2,
      period_start: 1,
      period_end: 2,
      room_building: "H6",
      room_name: "101",
      campus: "CS1",
      weeks: null,
    };

    expect(adaptScheduleDTO(dto).weeks).toEqual([]);
  });
});

describe("adaptClassDTO", () => {
  it("maps a normal class dto correctly", () => {
    const raw = {
      class_id: "CLS01",
      group_class: "01",
      language: "VN",
      practice_capacity: 30,
      enrolled: "20 / 30",
      class_enrollment: 20,
      theory_lecturer: "Thầy A",
      practice_lecturer: "Cô B",
      theory_capacity: 50,
      schedules: [
        {
          day_of_week: 2,
          period_start: 1,
          period_end: 3,
          room_building: "H6",
          room_name: "101",
          campus: "CS1",
          weeks: "1|2|3",
        },
      ],
    } as any;

    expect(adaptClassDTO(raw)).toEqual({
      class_id: "CLS01",
      group_class: "01",
      language: "VN",
      practice_capacity: 30,
      enrolled: "20 / 30",
      theory_lecturer: "Thầy A",
      practice_lecturer: "Cô B",
      theory_capacity: 50,
      schedules: [
        {
          day_of_week: 2,
          period: [1, 2, 3],
          room: "H6-101",
          campus: "CS1",
          bt_tn: false,
          weeks: [1, 2, 3],
        },
      ],
    });
  });

  it("uses raw.enrolled if provided", () => {
    const raw = {
      class_id: "CLS01",
      group_class: "01",
      language: "VN",
      practice_capacity: 30,
      enrolled: "custom enrolled text",
      class_enrollment: 99,
      theory_lecturer: "Thầy A",
      practice_lecturer: "Cô B",
      theory_capacity: 50,
      schedules: [],
    } as any;

    expect(adaptClassDTO(raw).enrolled).toBe("custom enrolled text");
  });

  it("falls back to class_enrollment / practice_capacity when enrolled is missing", () => {
    const raw = {
      class_id: "CLS01",
      group_class: "01",
      language: "VN",
      practice_capacity: 40,
      enrolled: undefined,
      class_enrollment: 25,
      theory_lecturer: "Thầy A",
      practice_lecturer: "Cô B",
      theory_capacity: 50,
      schedules: [],
    } as any;

    expect(adaptClassDTO(raw).enrolled).toBe("25 / 40");
  });

  it("falls back to theory_capacity when practice_capacity is missing", () => {
    const raw = {
      class_id: "CLS01",
      group_class: "01",
      language: "VN",
      practice_capacity: undefined,
      enrolled: undefined,
      class_enrollment: 25,
      theory_lecturer: "Thầy A",
      practice_lecturer: "Cô B",
      theory_capacity: 60,
      schedules: [],
    } as any;

    expect(adaptClassDTO(raw).enrolled).toBe("25 / 60");
  });

  it("falls back to 0 when both practice_capacity and theory_capacity are missing", () => {
    const raw = {
      class_id: "CLS01",
      group_class: "01",
      language: "VN",
      practice_capacity: undefined,
      enrolled: undefined,
      class_enrollment: 25,
      theory_lecturer: "Thầy A",
      practice_lecturer: "Cô B",
      theory_capacity: undefined,
      schedules: [],
    } as any;

    expect(adaptClassDTO(raw).enrolled).toBe("25 / 0");
  });

  it("returns empty schedules when schedules is undefined", () => {
    const raw = {
      class_id: "CLS01",
      group_class: "01",
      language: "VN",
      practice_capacity: 30,
      enrolled: undefined,
      class_enrollment: 20,
      theory_lecturer: "Thầy A",
      practice_lecturer: "Cô B",
      theory_capacity: 50,
      schedules: undefined,
    } as any;

    expect(adaptClassDTO(raw).schedules).toEqual([]);
  });
});

describe("adaptClassDTOList", () => {
  it("maps a list of class dto", () => {
    const list = [
      {
        class_id: "CLS01",
        group_class: "01",
        language: "VN",
        practice_capacity: 30,
        enrolled: "20 / 30",
        class_enrollment: 20,
        theory_lecturer: "Thầy A",
        practice_lecturer: "Cô B",
        theory_capacity: 50,
        schedules: [],
      },
      {
        class_id: "CLS02",
        group_class: "02",
        language: "EN",
        practice_capacity: 35,
        enrolled: "10 / 35",
        class_enrollment: 10,
        theory_lecturer: "Thầy C",
        practice_lecturer: "Cô D",
        theory_capacity: 45,
        schedules: [],
      },
    ] as any;

    const result = adaptClassDTOList(list);

    expect(result).toHaveLength(2);
    expect(result[0].class_id).toBe("CLS01");
    expect(result[1].class_id).toBe("CLS02");
  });

  it("returns empty array when list is undefined", () => {
    expect(adaptClassDTOList(undefined as any)).toEqual([]);
  });
});
