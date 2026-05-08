import {
  useMutation,
  useQueryClient,
  type UseMutationOptions,
} from "@tanstack/react-query";
import { isOk, type APIResponse } from "@shared/api/types";
import { withdrawClass } from "../api/withdraw-class";
import type { WithdrawClassResponse } from "../api/types";
import { showToast } from "@shared/lib/toast";
import { getUserIdClient } from "@shared/lib/auth/get-user-id";
import { viWithdrawMessageFromHttpStatus } from "../lib/http-vi";

type WithdrawClassVars = {
  classID: string;
  // student_id: string;
};

type WithdrawClassError = Error;

export function useWithdrawClass(
  // options?: UseMutationOptions<
  //   APIResponse<WithdrawClassResponse>,
  //   WithdrawClassError,
  //   WithdrawClassVars
  // >
  classID: string
) {
  return useMutation<
    APIResponse<WithdrawClassResponse>,
    WithdrawClassError,
    WithdrawClassVars
  >({
    mutationKey: ["registration", "withdraw-class", classID],
    mutationFn: async ({ classID }) => {
      const userId = getUserIdClient();
      if (!userId) throw new Error("Not authenticated");
      const res = await withdrawClass(classID, userId);

      if (!isOk(res)) {
        const httpStatus = res.metadata?.http_status;
        const message = viWithdrawMessageFromHttpStatus(
          httpStatus ?? 0,
          res.error?.message
        );
        throw new Error(message);
      }

      return res;
    },
    onSuccess: async (...args) => {
      // Invalidate các query liên quan để UI tự refresh
      // Bạn có thể đổi queryKey theo hệ thống key của project
      // await queryClient.invalidateQueries({ queryKey: ["registration"] });
      // await queryClient.invalidateQueries({
      //   queryKey: ["registration", "classes"],
      // });
      // options?.onSuccess?.(...args);
      showToast("info", {
        action: `Hủy đăng ký môn học thành công`,
        message: `Vui lòng chờ xác nhận từ hệ thống`,
      });
    },
    onError: (...args) => {
      // options?.onError?.(...args);
      showToast("error", {
        action: `Hủy đăng ký môn học thất bại`,
        message: `Lỗi: ${args[0].message}`,
      });
    },
    // ...options,
  });
}
