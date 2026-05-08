"use client";

import { Button } from "@shared/ui/button";
import { useRegisterClass } from "../../model/use-register-class";
import { usePeriod } from "@entities/period";
export function RegisterCourseButton({
  courseID,
  classID,
  group_class,
  subject_code,
  subject_name,
}: {
  courseID: number;
  classID: number;
  group_class: string;
  subject_code: string;
  subject_name: string;
}) {
  const registerClassMutation = useRegisterClass(courseID, classID);
  const period = usePeriod();

  return (
    <Button
      onClick={() =>
        registerClassMutation.mutate({
          course_id: courseID,
          class_id: classID,
          period_id: period?.period_id ?? 0,
          has_schedules: true,
          group_class: group_class,
          subject_code: subject_code,
          subject_name: subject_name,
        })
      }
      size="sm"
    >
      Chọn
    </Button>
  );
}
