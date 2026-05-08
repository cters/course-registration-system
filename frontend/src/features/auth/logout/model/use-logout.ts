// src/features/auth/logout/model/use-logout.ts

import { useMutation, useQueryClient } from "@tanstack/react-query";

import { logout } from "../api/logout";
import { USER_ID_KEY } from "@shared/lib/auth/get-user-id";

const userQueryKey = ["user"];

export const useLogout = ({
  onSuccess,
  onSettled,
}: { onSuccess?: () => void; onSettled?: () => void } = {}) => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: logout,

    // onSuccess: () => {
    //   queryClient.setQueryData(userQueryKey, null);
    //   queryClient.removeQueries({ queryKey: userQueryKey });

    //   if (typeof window !== "undefined") {
    //     localStorage.removeItem(USER_ID_KEY);
    //   }

    //   onSuccess?.();
    // },

    onSuccess: () => {
      onSuccess?.();
    },

    onSettled: () => {
      queryClient.setQueryData(userQueryKey, null);
      queryClient.removeQueries({ queryKey: userQueryKey });

      // Nếu muốn clear toàn bộ cache app sau logout:
      queryClient.clear();

      if (typeof window !== "undefined") {
        localStorage.removeItem(USER_ID_KEY);
      }

      onSettled?.();
    },
  });
};
