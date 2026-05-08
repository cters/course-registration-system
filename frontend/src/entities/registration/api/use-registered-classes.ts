"use client";

import { useQuery } from "@tanstack/react-query";
import { regisClassesQueryOptions } from "./queries";
import { useMemo } from "react";

export const useRegisteredClassesQuery = (params: {
  studentID?: string;
  periodID?: string;
  enabled?: boolean;
}) => {
  const studentID = useMemo(() => params.studentID?.trim(), [params.studentID]);
  const periodID = useMemo(() => params.periodID?.trim(), [params.periodID]);

  const enabled = !!studentID && !!periodID && (params.enabled ?? true);

  return useQuery({
    ...regisClassesQueryOptions({
      studentID: studentID ?? "",
      periodID: periodID ?? "",
    }),
    enabled,
    staleTime: 0,
    gcTime: 5 * 60_000,
    refetchOnMount: "always",
    refetchOnWindowFocus: true,
    refetchOnReconnect: true,
    // staleTime: 60_000,
    // gcTime: 10 * 60_000,
    // refetchOnWindowFocus: false,
  });
};
