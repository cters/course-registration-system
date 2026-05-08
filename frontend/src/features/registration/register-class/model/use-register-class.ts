"use client";

import { useMutation } from "@tanstack/react-query";
import { registerClass } from "../api/register-class/register-class";
import { getUserIdClient } from "@shared/lib/auth/get-user-id";
import { RegisterClassInput } from "../api/register-class/types";
import { showToast } from "@shared/lib/toast";
import { isOk } from "@shared/api/types";
import { viMessageFromHttpStatus } from "@shared/api/regis/http-vi";

export function useRegisterClass(courseID: number, classID: number) {
  return useMutation({
    mutationKey: ["register-class", courseID, classID],
    mutationFn: async (vars: RegisterClassInput) => {
      const userId = getUserIdClient();
      if (!userId)
        throw new Error("Chưa xác thực người dùng! Vui lòng đăng nhập.");

      const res = await registerClass({
        ...vars,
        student_id: userId!,
        registration_date: new Date().toISOString(),
      });
      if (!isOk(res)) {
        const httpStatus = res.metadata?.http_status;
        const message = viMessageFromHttpStatus(
          httpStatus ?? 0,
          res.error?.message,
        );
        throw new Error(message || "Register class failed");
      }

      return res.data;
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
