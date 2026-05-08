"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { swapClass } from "../api/swap-class";
import { getUserIdClient } from "@shared/lib/auth/get-user-id";
import { SwapClassReq } from "../api/types";
import { showToast } from "@shared/lib/toast";
import { getQueryClient } from "@shared/lib/get-query-client";
import { classQueryKeys } from "@entities/course-class/api/use-get-classes";
import { isOk } from "@shared/api/types";
import { viMessageFromHttpStatus } from "@shared/api/regis/http-vi";

export type SwapClassInput = Omit<
  SwapClassReq,
  "student_id" | "registration_date"
> & {
  subject_code: string;
  subject_name: string;

  new_group_class: string;
  group_class: string;
};

export function useSwapClass(classID: string) {
  const queryClient = getQueryClient();
  return useMutation({
    mutationKey: ["registration", "swap-class", classID],
    mutationFn: async (vars: SwapClassInput) => {
      const userId = getUserIdClient();
      if (!userId)
        throw new Error("Chưa xác thực người dùng! Vui lòng đăng nhập.");

      const res = await swapClass(classID, {
        new_class_id: vars.new_class_id,
        student_id: userId!,
      });

      if (!isOk(res)) {
        const httpStatus = res.metadata?.http_status;
        const message = viMessageFromHttpStatus(
          httpStatus ?? 0,
          res.error?.message,
        );
        throw new Error(message || "Swap class failed");
      }
      return res;
    },
    onError: (error, vars) => {
      showToast("error", {
        action: `Chuyển lớp môn ${vars.subject_code} - ${vars.subject_name} lớp ${vars.group_class} sang lớp ${vars.new_group_class} thất bại`,
        message: `Lỗi: ${error.message}`,
      });
    },
    onSuccess: (_, vars) => {
      queryClient.invalidateQueries({
        queryKey: classQueryKeys.byCourseId(classID),
      });
      showToast("info", {
        action: `Chuyển lớp môn ${vars.subject_code} - ${vars.subject_name} lớp ${vars.group_class} sang lớp ${vars.new_group_class} đã được ghi nhận`,
        message: `Vui lòng chờ xác nhận từ hệ thống`,
      });
    },
  });
}
