import { api } from "@shared/lib/api-client";
import { isOk, type APIResponse } from "@shared/api/types";
import { env, isDev } from "@shared/config/env";
import { WithdrawClassResponse } from "./types";

export const withdrawClass = async (
  classID: string,
  student_id: string
): Promise<APIResponse<WithdrawClassResponse>> => {
  return await api.delete<WithdrawClassResponse>(
    `${env.apiUrl}/v1/api/registration/${classID}`,
    {
      body: {
        student_id,
      },
    }
  );
};
