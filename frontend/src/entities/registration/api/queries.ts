import { ApiErr, isOk } from "@shared/api/types";
import type { RegistrationClassesReq } from "./dto";
import { getRegistrationClasses } from "./get-registration-class";
import { adaptRegistrationClassDTO } from "./mapper";

export const regisClassesQueryKey = ({
  studentID,
  periodID,
}: {
  studentID: string;
  periodID: string;
}) => ["registration", "classes", studentID.trim(), periodID.trim()] as const;

export const regisClassesQueryOptions = (params: RegistrationClassesReq) => ({
  queryKey: regisClassesQueryKey({
    studentID: params.studentID,
    periodID: params.periodID,
  }),

  queryFn: async ({ signal }: { signal: any }) => {
    const res = await getRegistrationClasses({
      studentID: params.studentID,
      periodID: params.periodID,
      signal,
    });

    if (!isOk(res)) {
      const err = res.error as ApiErr["error"];
      throw new Error(err?.message ?? "Failed to fetch registration classes");
    }

    return adaptRegistrationClassDTO(res.data ?? []);
  },
});
