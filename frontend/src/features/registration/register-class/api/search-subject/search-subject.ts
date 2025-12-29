import { api } from "@shared/api/api-client";
import type { APIResponse } from "@shared/api/types";
import { env } from "@shared/config/env";
import type { SearchResponse } from "./types";

export const searchSubject = async (
  subject_id: string,
  semester_id: number
): Promise<APIResponse<SearchResponse>> => {
  const qs = new URLSearchParams({
    subject_id,
    semester_id: semester_id.toString(),
  }).toString();

  return api.get<SearchResponse>(`${env.apiUrl}/v1/api/course?${qs}`);
};
