import { CreditChip, IdChip } from "@shared/ui/chip";
import { Course } from "../model/types";

export function CourseBaseCells({ course }: { course: Course }) {
  return (
    <>
      <td>
        <IdChip text={String(course.id)} />
        <IdChip text={course.code} />
      </td>
      <td colSpan={3}>
        <strong>{course.name ?? "Unknown"}</strong>
      </td>
      <td className="text-center">
        <CreditChip credits={course.credits} />
      </td>
    </>
  );
}
