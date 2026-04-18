import { RegistrationEvent, RegistrationEventType } from "./types";

export const toastFromRegisEvent = (ev: RegistrationEvent) => {
  switch (ev.EventType) {
    case RegistrationEventType.REGISTER_CLASS:
      return {
        kind: "success" as const,
        message: "Đăng ký lớp thành công",
        action: "Dữ liệu đăng ký đã được cập nhật",
      };

    case RegistrationEventType.WITHDRAW_CLASS:
      return {
        kind: "success" as const,
        message: "Hủy lớp thành công",
        action: "Dữ liệu đăng ký đã được cập nhật",
      };

    case RegistrationEventType.SWAP_CLASS:
      return {
        kind: "success" as const,
        message: "Đổi lớp thành công",
        action: "Dữ liệu đăng ký đã được cập nhật",
      };

    case RegistrationEventType.REGISTER_CLASS_FAILED:
      return {
        kind: "error" as const,
        message: ev.Error?.trim()
          ? `Đăng ký thất bại: ${ev.Error}`
          : "Đăng ký thất bại",
        action: "Bạn có thể thử chọn lớp khác hoặc tải lại trang",
      };

    case RegistrationEventType.WITHDRAW_CLASS_FAILED:
      return {
        kind: "error" as const,
        message: ev.Error?.trim()
          ? `Hủy lớp thất bại: ${ev.Error}`
          : "Hủy lớp thất bại",
        action: "Bạn có thể thử lại hoặc tải lại trang",
      };

    case RegistrationEventType.SWAP_CLASS_FAILED:
      return {
        kind: "error" as const,
        message: ev.Error?.trim()
          ? `Đổi lớp thất bại: ${ev.Error}`
          : "Đổi lớp thất bại",
        action: "Bạn có thể thử lớp khác hoặc tải lại trang",
      };

    default:
      return {
        kind: "success" as const,
        message: "Cập nhật đăng ký thành công",
        action: "Dữ liệu đăng ký đã được cập nhật",
      };
  }
};
