import { CreditChip, IdChip } from "@shared/ui/chip";
import { Course } from "../model/types";

export function CourseBaseCells({
  idx,
  course,
}: {
  idx?: number;
  course: Course;
}) {
  return (
    <>
      <td>
        <div>
          <IdChip text={String(idx ?? course.id)} />
          <IdChip text={course.code} />
        </div>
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
