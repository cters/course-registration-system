import { api } from "@shared/api/api-client";
import { isOk, type APIResponse } from "@shared/api/types";
import { env, isDev } from "@shared/config/env";
import { SwapClassReq } from "./types";

export const swapClass = async (
  classID: string,
  req: SwapClassReq
): Promise<APIResponse<String>> => {
  return await api.patch<String>(
    `${env.apiUrl}/v1/api/registration/${classID}`,
    { ...req }
  );
};
