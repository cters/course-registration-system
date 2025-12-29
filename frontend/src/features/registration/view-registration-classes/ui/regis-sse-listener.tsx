"use client";
import { getUserIdClient } from "@shared/lib/auth/get-user-id";
import { useRegisSSE } from "../model/use-regis-result-sse";

export function RegisSSEListener({
  studentID,
  periodID,
}: {
  studentID?: string;
  periodID?: string;
}) {
  console.log("RegisSSEListener render", studentID, !!studentID);
  useRegisSSE({
    studentID: studentID ?? "",
    periodID: periodID ?? "",
    enabled: !!studentID && !!periodID,
  });
  return null;
}
