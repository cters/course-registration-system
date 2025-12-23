import { api } from "@shared/lib/api-client";
import { isOk, type APIResponse } from "@shared/api/types";
import { env, isDev } from "@shared/config/env";
import { RegisterClassReq, RegisterClassResponse } from "./types";

export const registerClass = async (
  req: RegisterClassReq
): Promise<APIResponse<RegisterClassResponse>> => {
  return await api.post<RegisterClassResponse>(
    `${env.apiUrl}/v1/api/registration/register`,
    { body: req }
  );
};
