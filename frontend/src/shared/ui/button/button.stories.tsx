// components/ui/button/Button.stories.tsx
import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { Button } from "./button";

const meta: Meta<typeof Button> = {
  // title: "Components/Button",
  component: Button,
  tags: ["autodocs"],
  argTypes: {
    variant: {
      control: "select",
      options: [
        "primary",
        "secondary",
        "outline",
        "ghost",
        "link",
        "destructive",
      ],
    },
    size: {
      control: "select",
      options: ["sm", "md", "lg", "icon"],
    },
    shape: {
      control: "select",
      options: ["rounded", "pill", "square"],
    },
    block: { control: "boolean" },
    elevated: { control: "boolean" },
    isLoading: { control: "boolean" },
    loadingText: { control: "text" },

    // Ẩn mấy prop nhận ReactNode khỏi Controls (nếu cần chỉnh thì gõ code trong “Show code”)
    leadingIcon: { table: { disable: true } },
    trailingIcon: { table: { disable: true } },

    // Polymorphic: nếu muốn mở control thì bật cái dưới và nhập href khi as="a"
    // as: { control: 'select', options: ['button', 'a'] },
    // href: { control: 'text' },

    onClick: { action: "clicked" },
  },
  args: {
    children: "Button",
    variant: "primary",
    size: "md",
    shape: "rounded",
    block: false,
    elevated: false,
    isLoading: false,
    loadingText: "Processing…",
  },
};
export default meta;

type Story = StoryObj<typeof meta>;

/** Primary UI component for user interaction */
export const Playground: Story = {};
