import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { Timetable } from "./timetable";
import { subjectItemFactory } from "@entities/registration/__tests__/factories";

const meta: Meta<typeof Timetable> = {
  //   title: "Features/Registration/View Registration Classes/Timetable",
  component: Timetable,
} satisfies Meta<typeof Timetable>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    data: [],
  },
};

export const RandomSuccess: Story = {
  args: {
    data: subjectItemFactory.buildList(8, { registration_status: "success" }),
  },
};
