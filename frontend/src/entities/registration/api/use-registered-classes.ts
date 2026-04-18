"use client";

import { useQuery } from "@tanstack/react-query";
import { regisClassesQueryOptions } from "./queries";

export const useRegisteredClassesQuery = (params: {
  studentID?: string;
  periodID?: string;
  enabled?: boolean;
}) => {
  const studentID = params.studentID?.trim();
  const periodID = params.periodID?.trim();

  const enabled = (params.enabled ?? true) && !!studentID && !!periodID;

  return useQuery({
    ...regisClassesQueryOptions({
      studentID: studentID ?? "",
      periodID: periodID ?? "",
    }),
    enabled,
    staleTime: 60_000,
    gcTime: 10 * 60_000,
    refetchOnWindowFocus: false,
  });
};
