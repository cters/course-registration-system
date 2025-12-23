import { api } from "@shared/api/api-client";
import { isOk, type APIResponse } from "@shared/api/types";
import { env, isDev } from "@shared/config/env";
import { RegistrationClassesReq, RegistrationClassRaw } from "./types";
// import { SwapClassReq } from "./types";

export const viewRegistrationClasses = async ({
  studentID,
  periodID,
}: RegistrationClassesReq): Promise<APIResponse<RegistrationClassRaw[]>> => {
  return await api.get<RegistrationClassRaw[]>(
    `${env.apiUrl}/v1/api/registration/student/${studentID}/period/${periodID}/classes`
  );
};
