import { ApiErr, isOk } from "@shared/api/types";
import type { RegistrationClassesReq } from "../api/types";
import { viewRegistrationClasses } from "../api/view-registration-class";
import { mapRegisClassRowsToCourseClass } from "../lib/transform/regis-raw-to-course-class";

export const regisClassesQueryOptions = (params: RegistrationClassesReq) => ({
  queryKey: [
    "registration",
    "classes",
    params.studentID,
    params.periodID,
  ] as const,
  queryFn: async () => {
    const res = await viewRegistrationClasses({
      studentID: params.studentID!,
      periodID: params.periodID!,
    });

    if (!isOk(res)) {
      const err = res.error as ApiErr["error"];
      throw new Error(err?.message ?? "Failed to fetch registration classes");
    }

    return mapRegisClassRowsToCourseClass(res.data ?? []);
  },
});
