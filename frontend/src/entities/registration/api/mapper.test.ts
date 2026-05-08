import { describe, expect, it, vi } from "vitest";
import { adaptRegistrationClassDTO } from "./mapper";

vi.mock("@entities/course-class/@x/registration", () => ({
  adaptScheduleDTO: (s: any) => ({
    day_of_week: s.day_of_week,
    period: [s.period_start, s.period_end],
    room: "A-101",
    campus: s.campus ?? "",
    bt_tn: false,
    weeks: [1, 2, 3],
  }),
}));

describe("adaptRegistrationClassDTO", () => {
  it("returns [] when rows is undefined", () => {
    expect(adaptRegistrationClassDTO(undefined)).toEqual([]);
  });

  it("maps valid row correctly", () => {
    const rows: any[] = [
      {
        class_id: "CLS01",
        group_class: "01",
        language: "VN",
        practice_capacity: 40,
        theory_lecturer: "Thầy A",
        practice_lecturer: "Cô B",
        theory_capacity: 100,
        schedules: [
          {
            day_of_week: 2,
            period_start: 1,
            period_end: 3,
            room_building: "H6",
            room_name: "101",
            campus: "CS1",
            weeks: "1-3",
          },
        ],
        subject_code: "MATH101",
        subject_name: "Giải tích 1",
        current_enrollment: 35,
        course_id: 123,
        registration_status: "OPEN",
        IsActive: true,
      },
    ];

    const result = adaptRegistrationClassDTO(rows, {
      creditsBySubjectCode: {
        MATH101: 3,
      },
    });

    expect(result).toEqual([
      {
        course: {
          id: "123",
          code: "MATH101",
          name: "Giải tích 1",
          credits: 3,
        },
        class_info: {
          class_id: "CLS01",
          group_class: "01",
          language: "VN",
          practice_capacity: 40,
          enrolled: "35 / 40",
          theory_lecturer: "Thầy A",
          practice_lecturer: "Cô B",
          theory_capacity: 100,
          schedules: [
            {
              day_of_week: 2,
              period: [1, 3],
              room: "A-101",
              campus: "CS1",
              bt_tn: false,
              weeks: [1, 2, 3],
            },
          ],
        },
        IsActive: true,
        registration_status: "OPEN",
      },
    ]);
  });

  it("uses fallback values when fields are missing", () => {
    const rows: any[] = [
      {
        class_id: null,
        group_class: null,
        language: null,
        practice_capacity: null,
        theory_lecturer: null,
        practice_lecturer: null,
        theory_capacity: null,
        schedules: null,
        subject_code: null,
        subject_name: null,
        current_enrollment: null,
        course_id: null,
        registration_status: null,
        IsActive: null,
      },
    ];

    const result = adaptRegistrationClassDTO(rows);

    expect(result).toEqual([
      {
        course: {
          id: "",
          code: "CODE_UNKNOWN",
          name: "Chưa có tên môn học",
          credits: 4,
        },
        class_info: {
          class_id: "",
          group_class: "",
          language: "",
          practice_capacity: 0,
          enrolled: "0 / 0",
          theory_lecturer: "",
          practice_lecturer: "",
          theory_capacity: 0,
          schedules: [],
        },
        IsActive: false,
        registration_status: "",
      },
    ]);
  });

  it("uses default credits = 4 when subject code is not found", () => {
    const rows: any[] = [
      {
        class_id: "CLS01",
        group_class: "01",
        language: "EN",
        practice_capacity: 50,
        theory_lecturer: "Lecturer 1",
        practice_lecturer: "Lecturer 2",
        theory_capacity: 80,
        schedules: [],
        subject_code: "PHY101",
        subject_name: "Physics",
        current_enrollment: 20,
        course_id: 99,
        registration_status: "OPEN",
        IsActive: true,
      },
    ];

    const result = adaptRegistrationClassDTO(rows, {
      creditsBySubjectCode: {
        MATH101: 3,
      },
    });

    expect(result[0].course.credits).toBe(4);
  });

  it("treats non-array schedules as empty array", () => {
    const rows: any[] = [
      {
        class_id: "CLS01",
        group_class: "01",
        language: "EN",
        practice_capacity: 50,
        theory_lecturer: "Lecturer 1",
        practice_lecturer: "Lecturer 2",
        theory_capacity: 80,
        schedules: "oops",
        subject_code: "PHY101",
        subject_name: "Physics",
        current_enrollment: 20,
        course_id: 99,
        registration_status: "OPEN",
        IsActive: true,
      },
    ];

    const result = adaptRegistrationClassDTO(rows);

    expect(result[0].class_info.schedules).toEqual([]);
  });
});
