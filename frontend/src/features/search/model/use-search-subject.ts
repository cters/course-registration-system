"use client";

import { useQuery } from "@tanstack/react-query";
import { searchSubject } from "../api/search-subject";
import { isOk, type ApiErr } from "@shared/api/types";
import type { Course } from "@entities/course/model/types";
import { toCourse } from "../model/mappers";

export function useSearchSubject(subjectCode?: string) {
  const subject_code = subjectCode?.trim() ?? "";
  const enabled = subject_code.length > 0;

  return useQuery<Course[], Error>({
    queryKey: ["subjects", "search", subject_code],
    enabled,
    queryFn: async () => {
      const res = await searchSubject(subject_code);

      if (!isOk(res)) {
        const err = res.error as ApiErr["error"];
        throw new Error(err?.message ?? "Failed to fetch search subjects");
      }

      return (res.data ?? []).map(toCourse);
    },
    refetchOnWindowFocus: false,
  });
}
