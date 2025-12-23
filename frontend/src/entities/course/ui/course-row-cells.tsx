import { Course } from "../model/types";
import { CourseBaseCells } from "./course-base-cells";

export function CourseRowCells({
  course,
  rightCell,
}: {
  course: Course;
  rightCell?: React.ReactNode;
}) {
  return (
    <>
      <CourseBaseCells course={course} />
      <td>{rightCell}</td>
    </>
  );
}
