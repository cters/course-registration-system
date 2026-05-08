import { useQuery, type UseQueryOptions } from "@tanstack/react-query";
import { isOk, type APIResponse } from "@shared/api/types";

import type { ClassDTO } from "./dtos";
import { getClassesByCourseId } from "./get-classes";
import { adaptClassDTOList } from "./mappers";

import type { Class } from "../model/types";

export const classQueryKeys = {
  byCourseId: (courseId: string) => ["classes", "by-course", courseId] as const,
};

type UseGetClassesOptions = Omit<
  UseQueryOptions<Class[], Error>,
  "queryKey" | "queryFn"
>;

export function useGetClassesByCourseId(
  courseId: number,
  options?: UseGetClassesOptions,
) {
  return useQuery<Class[], Error>({
    queryKey: courseId
      ? classQueryKeys.byCourseId(courseId.toString())
      : ["classes", "by-course", "none"],
    enabled: courseId > 0 && (options?.enabled ?? true),

    queryFn: async () => {
      if (!courseId) return [];

      const res: APIResponse<ClassDTO[]> = await getClassesByCourseId(courseId);

      if (!isOk(res)) {
        throw new Error(res.error?.message ?? "Get classes failed");
      }

      return adaptClassDTOList(res.data ?? []);
    },
    staleTime: 30_000,
    gcTime: 5 * 60_000,

    ...options,
  });
}
