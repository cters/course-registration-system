import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { Table } from "./table";

const meta: Meta<typeof Table> = {
  component: Table,
  tags: ["autodocs"],
};

export default meta;

type Schedule = {
  weekday: string;
  tiet: number;
  room: string;
  campus: string;
  isLab: boolean;
  weeks: number[];
};

const data: Schedule[] = [
  {
    weekday: "Thứ 2",
    tiet: 1,
    room: "A1.101",
    campus: "Cơ sở 1",
    isLab: false,
    weeks: [1, 2, 3, 4, 5],
  },
  {
    weekday: "Thứ 4",
    tiet: 3,
    room: "B2.202",
    campus: "Cơ sở 2",
    isLab: true,
    weeks: [1, 3, 5, 7, 9],
  },
];

type Story = StoryObj<typeof meta>;

/** Primary UI component for user interaction */
export const Playground: Story = {
  args: {
    data: data,
    columns: [
      { label: "Thứ", key: "weekday" },
      { label: "Tiết", key: "tiet" },
      { label: "Phòng", key: "room" },
      { label: "Cơ sở", key: "campus" },
      { label: "BT/TN", key: "isLab" },
      { label: "Tuần", key: "weeks" },
    ],
  },
};
