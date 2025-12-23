"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { registerClass } from "../api/register-class";
import { getUserIdClient } from "@shared/lib/auth/get-user-id";
import { RegisterClassReq } from "../api/types";
import { showToast } from "@shared/lib/toast";

type RegisterClassInput = Omit<
  RegisterClassReq,
  "student_id" | "registration_date"
> & {
  subject_code: string;
  subject_name: string;

  group_class: string;
};

export function useRegisterClass(courseID: string, classID: string) {
  return useMutation({
    mutationKey: ["register-class", courseID, classID],
    mutationFn: async (vars: RegisterClassInput) => {
      const userId = getUserIdClient();
      if (!userId) throw new Error("Not authenticated");

      return registerClass({
        ...vars,
        student_id: userId!,
        registration_date: new Date().toISOString(),
      });
    },
    onError: (error, vars) => {
      showToast("error", {
        action: `Đăng ký môn ${vars.subject_code} - ${vars.subject_name} lớp ${vars.group_class} thất bại`,
        message: `Lỗi: ${error.message}`,
      });
    },
    onSuccess: (_, vars) => {
      showToast("info", {
        action: `Đăng ký môn ${vars.subject_code} - ${vars.subject_name} lớp ${vars.group_class} đã được ghi nhận`,
        message: `Vui lòng chờ xác nhận từ hệ thống`,
      });
    },
  });
}
