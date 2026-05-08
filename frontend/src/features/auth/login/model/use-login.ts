import { APIResponse } from "@shared/api/types";
import { loginWithEmailAndPassword } from "../api/login";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { AuthResponse } from "../api/types";
import { USER_ID_KEY } from "@shared/lib/auth/get-user-id";

const userQueryKey = ["user"];

export const useLogin = ({ onSuccess }: { onSuccess?: () => void }) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: loginWithEmailAndPassword,
    onSuccess: (res: APIResponse<AuthResponse>) => {
      queryClient.setQueryData(userQueryKey, res.data);

      const userId = res?.data?.student_id;
      if (userId != null && typeof window !== "undefined") {
        localStorage.setItem(USER_ID_KEY, String(userId));
      }

      onSuccess?.();
    },
  });
};
