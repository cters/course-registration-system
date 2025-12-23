import {
  toast,
  type ToastContent,
  type ToastOptions,
  type Id,
} from "react-toastify";
import {
  ToastMessage,
  type ToastMessageProps,
} from "@shared/ui/toast/toast-message";
import { defaultToastOptions } from "./toast-options";

type ToastType = "success" | "error" | "info" | "warning" | "default";

export const showToast = (
  type: ToastType,
  payload: ToastMessageProps
  // options: Partial<ToastOptions> = {}
): Id => {
  // const opts = { ...defaultToastOptions, ...options };

  switch (type) {
    case "success":
      return toast.success(<ToastMessage {...payload} />);
    case "error":
      return toast.error(<ToastMessage {...payload} />);
    case "info":
      return toast.info(<ToastMessage {...payload} />);
    case "warning":
      return toast.warn(<ToastMessage {...payload} />);
    default:
      return toast(<ToastMessage {...payload} />);
  }
};
