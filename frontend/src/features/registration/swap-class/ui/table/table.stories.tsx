import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { SwapClassTableView } from "./table"; // Điều chỉnh đường dẫn cho đúng
import { Button } from "@shared/ui/button";

const meta: Meta<typeof SwapClassTableView> = {
  title: "Features/Registration/SwapClassTableView",
  component: SwapClassTableView,
  tags: ["autodocs"],
  // Thêm padding để table không sát mép màn hình Storybook
  decorators: [
    (Story) => (
      <div className="p-6 bg-white">
        <Story />
      </div>
    ),
  ],
};

export default meta;
type Story = StoryObj<typeof SwapClassTableView>;

// Dữ liệu giả mô phỏng danh sách lớp học
const mockClasses = [
  {
    class_id: "CLASS_00", // ID lớp hiện tại đang học
    group_class: "L00",
    language: "Tiếng Việt",
    practice_capacity: 30,
    enrolled: "25",
    theory_lecturer: "Nguyễn Văn A",
    practice_lecturer: "Trần Thị B",
    theory_capacity: 40,
    schedules: [
      {
        day_of_week: 2,
        period: [1, 2, 3],
        room: "A1.100",
        campus: "Cơ sở 1",
        bt_tn: false,
        weeks: [1, 2, 3, 4, 5, 6, 7, 8],
      },
    ],
  },
  {
    class_id: "CLASS_01", // ID lớp hiện tại đang học
    group_class: "L01",
    language: "Tiếng Việt",
    practice_capacity: 30,
    enrolled: "25",
    theory_lecturer: "Nguyễn Văn A",
    practice_lecturer: "Trần Thị B",
    theory_capacity: 40,
    schedules: [
      {
        day_of_week: 2,
        period: [1, 2, 3],
        room: "A1.100",
        campus: "Cơ sở 1",
        bt_tn: false,
        weeks: [1, 2, 3, 4, 5, 6, 7, 8],
      },
    ],
  },
];

export const Default: Story = {
  args: {
    data: mockClasses,
    isLoading: false,
    error: null,
    subject: {
      code: "INT1306",
      name: "Cấu trúc dữ liệu và Giải thuật",
      id: "1",
      credits: 3,
    },
    classInfo: {
      class_id: "CLASS_00", // ID lớp hiện tại đang học
      group_class: "L00",
      language: "Tiếng Việt",
      practice_capacity: 30,
      enrolled: "25",
      theory_lecturer: "Nguyễn Văn A",
      practice_lecturer: "Trần Thị B",
      theory_capacity: 40,
      schedules: [
        {
          day_of_week: 2,
          period: [1, 2, 3],
          room: "A1.100",
          campus: "Cơ sở 1",
          bt_tn: false,
          weeks: [1, 2, 3, 4, 5, 6, 7, 8],
        },
      ],
    },
    // Mock action hiển thị nút "Chọn"
    action: (row: any) => (
      <Button
        variant="primary"
        size="sm"
        onClick={() => console.log("Selected row:", row)}
      >
        Chọn
      </Button>
    ),
  },
};

export const Loading: Story = {
  args: {
    ...Default.args,
    data: [],
    isLoading: true,
  },
};

export const ErrorState: Story = {
  args: {
    ...Default.args,
    data: [],
    error: true,
  },
};

export const Empty: Story = {
  args: {
    ...Default.args,
    data: [],
  },
};
