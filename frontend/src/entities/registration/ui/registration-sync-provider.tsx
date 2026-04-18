"use client";
import { getUserIdClient } from "@shared/lib/auth/get-user-id";
import { useRegistrationSync } from "../model/use-registration-sync";

export function RegistrationSyncProvider({
  studentID,
  periodID,
}: {
  studentID?: string;
  periodID?: string;
}) {
  useRegistrationSync({
    studentID: studentID ?? "",
    periodID: periodID ?? "",
    enabled: !!studentID && !!periodID,
  });
  return null;
}
