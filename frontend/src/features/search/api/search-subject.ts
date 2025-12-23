import { api } from "@shared/api/api-client";
import type { APIResponse } from "@shared/api/types";
import { env } from "@shared/config/env";
import type { SearchSubjectResponse } from "./types";

export const searchSubject = async (
  subject_code: string
): Promise<APIResponse<SearchSubjectResponse[]>> => {
  const qs = new URLSearchParams({ subject_code }).toString();

  return api.get<SearchSubjectResponse[]>(
    `${env.apiUrl}/v1/api/subject/search?${qs}`
  );
};
