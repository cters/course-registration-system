import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { Card } from "./card";

const meta: Meta<typeof Card> = {
  //   title: "Components/Card",
  component: Card,
  tags: ["autodocs"],
};

export default meta;

type Story = StoryObj<typeof meta>;

/** Primary UI component for user interaction */
export const Playground: Story = {
  args: {
    // header: "Card header",
    header: { title: "Card header", divider: true, padded: true },
    body: "Card body",
    children: "Card content",
    shadow: "md",
    rounded: "md",
  },
};
