import { api } from "@shared/api/api-client";
import { type APIResponse } from "@shared/api/types";
import { env } from "@shared/config/env";
import { RegistrationClassesReq, RegistrationClassDTO } from "./dto";
// import { SwapClassReq } from "./types";

export const getRegistrationClasses = async ({
  studentID,
  periodID,
  signal,
}: RegistrationClassesReq & { signal?: AbortSignal }): Promise<
  APIResponse<RegistrationClassDTO[]>
> => {
  return await api.get<RegistrationClassDTO[]>(
    `${env.apiUrl}/v1/api/registration/student/${studentID}/period/${periodID}/classes`,
    { signal },
  );
};
