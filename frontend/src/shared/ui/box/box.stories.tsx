import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import Box from "./index";
import { Button } from "../button";

const meta: Meta<typeof Box> = {
  //   title: "Components/Box",
  component: Box,
  tags: ["autodocs"],
};

export default meta;

type Story = StoryObj<typeof meta>;

/** Primary UI component for user interaction */
export const Playground: Story = {
  args: {
    title: "Box title",
    description: "Box description",
    children: <Button>Box content</Button>,
  },
};
