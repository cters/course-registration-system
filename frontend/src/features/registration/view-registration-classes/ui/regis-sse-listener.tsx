"use client";
import { getUserIdClient } from "@shared/lib/auth/get-user-id";
import { useRegisSSE } from "../model/use-regis-result-sse";

export function RegisSSEListener() {
  const userId = getUserIdClient();
  useRegisSSE({ studentID: userId ?? "", enabled: !!userId });
  return null;
}
