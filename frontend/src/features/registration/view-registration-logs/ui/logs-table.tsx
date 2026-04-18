import { Table } from "@shared/ui/table";

const mockLogs = [
  {
    timestamp: "16/03/2026 09:15:22",
    action: "Đăng nhập",
    details: "Người dùng admin đã đăng nhập vào hệ thống",
  },
  {
    timestamp: "16/03/2026 09:20:41",
    action: "Tạo mới",
    details: "Tạo mới tài khoản giảng viên: Nguyễn Văn A",
  },
  {
    timestamp: "16/03/2026 09:35:10",
    action: "Cập nhật",
    details: "Cập nhật thông tin lớp học phần CNTT101",
  },
  {
    timestamp: "16/03/2026 09:47:03",
    action: "Xóa",
    details: "Xóa bản ghi sinh viên có mã SV: 22110001",
  },
  {
    timestamp: "16/03/2026 10:02:18",
    action: "Xuất dữ liệu",
    details: "Xuất danh sách đăng ký học phần ra file Excel",
  },
  {
    timestamp: "16/03/2026 10:15:56",
    action: "Đăng xuất",
    details: "Người dùng admin đã đăng xuất khỏi hệ thống",
  },
];

export function LogsTable() {
  return (
    <Table
      size="md"
      coloredHeader
      className="
        [&_tbody_tr:nth-child(odd)]:bg-gray-50
        [&_tbody_tr:nth-child(even)]:bg-white
        [&_tbody_tr:hover]:bg-gray-100
      "
      columns={[
        { key: "timestamp", label: "Thời gian", width: "25%" },
        { key: "action", label: "Hành động", width: "25%" },
        { key: "details", label: "Chi tiết", width: "50%" },
      ]}
      data={mockLogs}
    />
  );
}
