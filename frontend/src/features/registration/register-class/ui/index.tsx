"use client";

import { Button } from "@shared/ui/button";
import { useRegisterClass } from "../model/use-register-class";
export function RegisterCourseButton({
  courseID,
  classID,
}: {
  courseID: string;
  classID: string;
}) {
  const registerClassMutation = useRegisterClass(courseID, classID);

  return (
    <Button
    // onClick={() =>
    //   registerClassMutation.mutate({ course_id: courseID, class_id: classID })
    // }
    >
      Chọn
    </Button>
  );
}
