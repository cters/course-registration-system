import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { TermCard } from "./";

const meta: Meta<typeof TermCard> = {
  component: TermCard,
  tags: ["autodocs"],
  parameters: {
    // Ép kiểu cho Next.js Server Component
    react: { rsc: true },
  },
};

export default meta;
type Story = StoryObj<typeof TermCard>;

const mockSemester: any = {
  semester_name: "Học kỳ 1/2025-2026",
  periods: [
    {
      period_id: "p1",
      period_name: "HK243_D1",
      period_description: "Đăng ký chính thức các học phần giai đoạn 1",
      start_date: new Date("2025-06-01T08:00:00"),
      end_date: new Date("2025-06-10T17:00:00"),
      is_active: true,
    },
    {
      period_id: "p2",
      period_name: "HK243_D2",
      period_description: "Đăng ký bổ sung và điều chỉnh học phần",
      start_date: new Date("2024-03-01T10:00:00"),
      end_date: new Date("2024-03-05T15:00:00"),
      is_active: false,
    },
  ],
};

export const Default: Story = {
  args: {
    semester: mockSemester,
    locale: "vi",
  },
};

export const ClosedAll: Story = {
  args: {
    semester: {
      ...mockSemester,
      semester_name: "Học kỳ 2/2025-2026",
      periods: mockSemester.periods.map((p: any) => ({
        ...p,
        is_active: false,
      })),
    },
    locale: "vi",
  },
};
