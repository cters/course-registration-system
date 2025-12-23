import { APIResponse } from "@shared/api/types";
import { api } from "@shared/lib/api-client";
import type { AuthResponse } from "./types";
import type { LoginInput } from "../model/schema";

export const loginWithEmailAndPassword = (
  data: LoginInput
): Promise<APIResponse<AuthResponse>> => {
  console.log("Logging in with data:", data);
  return api.post<AuthResponse>("/api/auth/login", data, { cache: "no-store" });
};
