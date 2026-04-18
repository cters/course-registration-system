import { ApiErr, isOk } from "@shared/api/types";
import type { RegistrationClassesReq } from "./dto";
import { getRegistrationClasses } from "./get-registration-class";
import { adaptRegistrationClassDTO } from "./mapper";

export const regisClassesQueryOptions = (params: RegistrationClassesReq) => ({
  queryKey: [
    "registration",
    "classes",
    params.studentID,
    params.periodID,
  ] as const,

  queryFn: async () => {
    const res = await getRegistrationClasses({
      studentID: params.studentID,
      periodID: params.periodID,
    });

    if (!isOk(res)) {
      const err = res.error as ApiErr["error"];
      throw new Error(err?.message ?? "Failed to fetch registration classes");
    }
    console.log("Fetched registration classes:", res.data[0]?.schedules[0]);

    return adaptRegistrationClassDTO(res.data ?? []);
  },
});
