import { Course } from "../model/types";
import { CourseBaseCells } from "./course-base-cells";

export function CourseRowCells({
  idx,
  course,
  rightCell,
}: {
  idx: number;
  course: Course;
  rightCell?: React.ReactNode;
}) {
  return (
    <>
      <CourseBaseCells idx={idx} course={course} />
      <td>{rightCell}</td>
    </>
  );
}
