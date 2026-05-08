import type { APIResponse } from "@shared/api/types";
import { api } from "@shared/api/api-client";

export const logout = (): Promise<APIResponse<{ message: string }>> => {
  console.log("Logging out");
  return api.post<{ message: string }>(
    "/api/auth/logout",
    {},
    { cache: "no-store" },
  );
};
