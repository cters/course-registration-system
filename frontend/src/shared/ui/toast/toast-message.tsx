import React from "react";

export type ToastMessageProps = {
  action: string; // ví dụ: "Đăng ký", "Rút lớp"
  message: string; // ví dụ: "Đang xử lý..." / "Thành công"
  detail?: React.ReactNode; // ví dụ: "Lớp A1 - Giải tích 1"
};

export function ToastMessage({ action, message, detail }: ToastMessageProps) {
  return (
    <div className="flex flex-col gap-1 px-1">
      <div className="text-[11px] uppercase tracking-wide opacity-90">
        <span className="font-semibold">{action}</span>
      </div>

      <div className="text-sm font-semibold leading-snug">
        <span className="font-medium">{message}</span>
      </div>

      {detail ? (
        <div className="text-xs opacity-90 leading-snug">{detail}</div>
      ) : null}
    </div>
  );
}
