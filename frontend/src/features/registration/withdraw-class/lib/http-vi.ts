import { viMessageFromHttpStatus } from "@shared/api/regis/http-vi";

export function viWithdrawMessageFromHttpStatus(
  status: number,
  serverMsg?: string
) {
  switch (status) {
    case 400:
      return "Dữ liệu gửi lên không hợp lệ. Vui lòng kiểm tra lại.";
    case 401:
      return "Bạn chưa đăng nhập hoặc phiên đã hết hạn. Vui lòng đăng nhập lại.";
    case 403:
      return "Bạn không có quyền thực hiện thao tác này.";
    case 404:
      return "Bạn chưa đăng ký lớp này.";
    case 409:
      return "Bạn đã đăng ký lớp này rồi.";
    case 422:
      return "Dữ liệu không hợp lệ (không vượt qua kiểm tra).";
    case 429:
      return "Hệ thống đang bận (quá nhiều yêu cầu). Vui lòng thử lại sau.";
    default:
      return viMessageFromHttpStatus(status, serverMsg);
  }
}
