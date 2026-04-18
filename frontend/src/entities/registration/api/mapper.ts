// import { Course } from "@entities/course/@x/registration";
// import { SubjectItem } from "../model/types";
// import { RegistrationClassDTO } from "./dto";
// import {
//   adaptScheduleDTO,
//   type Class,
// } from "@entities/course-class/@x/registration";

// export const adaptRegistrationClassDTO = (
//   rows: RegistrationClassDTO[],
//   opts?: {
//     creditsBySubjectCode?: Record<string, number>;
//   },
// ): SubjectItem[] => {
//   return rows.map((r, idx) => {
//     const { subject_code, subject_name, schedules, ...classRest } = r;

//     const course: Course = {
//       id: r.course_id.toString(),
//       code: subject_code ?? "CODE_UNKNOWN",
//       name: subject_name,
//       credits: opts?.creditsBySubjectCode?.[subject_code] ?? 4,
//     };

//     const class_info: Class = {
//       ...classRest,
//       enrolled: `${classRest.current_enrollment} / ${classRest.practice_capacity}`,
//       schedules: Array.isArray(schedules)
//         ? schedules.map(adaptScheduleDTO)
//         : [],
//     };

//     return {
//       course,
//       class_info,
//       IsActive: r.IsActive,
//       registration_status: r.registration_status,
//     };
//   });
// };

import { Course } from "@entities/course/@x/registration";
import { SubjectItem } from "../model/types";
import { RegistrationClassDTO } from "./dto";
import {
  adaptScheduleDTO,
  type Class,
} from "@entities/course-class/@x/registration";
import { toSafeString, toSafeNumber } from "@shared/lib/normalize";

export const adaptRegistrationClassDTO = (
  rows: RegistrationClassDTO[] | null | undefined,
  opts?: {
    creditsBySubjectCode?: Record<string, number>;
  },
): SubjectItem[] => {
  if (!Array.isArray(rows)) return [];

  return rows.map((r): SubjectItem => {
    const subjectCode = toSafeString(r?.subject_code, "CODE_UNKNOWN");
    const subjectName = toSafeString(r?.subject_name, "Chưa có tên môn học");

    const practiceCapacity = toSafeNumber(r?.practice_capacity, 0);
    const currentEnrollment = toSafeNumber(r?.current_enrollment, 0);

    const course: Course = {
      id: toSafeString(r?.course_id, ""),
      code: subjectCode || "CODE_UNKNOWN",
      name: subjectName,
      credits: opts?.creditsBySubjectCode?.[subjectCode] ?? 4,
    };

    const class_info: Class = {
      class_id: toSafeString(r?.class_id),
      group_class: toSafeString(r?.group_class),
      language: toSafeString(r?.language),
      practice_capacity: practiceCapacity,
      enrolled: `${currentEnrollment} / ${practiceCapacity}`,
      theory_lecturer: toSafeString(r?.theory_lecturer),
      practice_lecturer: toSafeString(r?.practice_lecturer),
      theory_capacity: toSafeNumber(r?.theory_capacity, 0),
      schedules: Array.isArray(r?.schedules)
        ? r.schedules.map(adaptScheduleDTO)
        : [],
    };

    return {
      course,
      class_info,
      IsActive: Boolean(r?.IsActive),
      registration_status: toSafeString(r?.registration_status),
    };
  });
};
