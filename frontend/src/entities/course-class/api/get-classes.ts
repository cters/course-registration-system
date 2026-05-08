import { api } from "@shared/api/api-client";
import { env } from "@shared/config/env";
import { ClassDTO } from "./dtos";

export const getClassesByCourseId = async (courseId: number) => {
  return await api.get<ClassDTO[]>(
    `${env.apiUrl}/v1/api/class/course/${courseId}`,
  );
};
