import { api } from "@shared/api/api-client";
import { isOk, type APIResponse } from "@shared/api/types";
import { env, isDev } from "@shared/config/env";
import { Class } from "../model/types";
import { ClassRaw } from "./types";

export const getClassesByCourseId = async (courseId: number) => {
  return await api.get<ClassRaw[]>(
    `${env.apiUrl}/v1/api/class/course/${courseId}`
  );
};
