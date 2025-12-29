import type { Course } from "@entities/course/model/types";
import type { SearchSubjectResponse } from "../../api/search-subject/types";

export const toCourse = (x: SearchSubjectResponse): Course => ({
  id: (x as any).course_id ?? "0",
  code: String(
    (x as any).id ??
      (x as any).subject_id ??
      (x as any).course_id ??
      (x as any).subjectId ??
      ""
  ),
  name: String((x as any).subject_title ?? (x as any).name ?? ""),
  credits: Number((x as any).subject_credit ?? (x as any).credit ?? 0),
});
