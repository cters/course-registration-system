import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { RegistrationList } from "./list";
import { subjectItemFactory } from "@entities/registration/__tests__/factories";

const meta: Meta<typeof RegistrationList> = {
  component: RegistrationList,
} satisfies Meta<typeof RegistrationList>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {
  args: {
    data: [],
  },
};

export const WithData: Story = {
  args: {
    data: subjectItemFactory.buildList(5, {
      registration_status: "success",
      IsActive: true,
    }),
  },
};

export const Locked: Story = {
  args: {
    data: subjectItemFactory.buildList(3, {
      registration_status: "success",
      IsActive: false,
    }),
    locked: false,
  },
};

export const WithSimpleAction: Story = {
  args: {
    data: subjectItemFactory.buildList(3, {
      registration_status: "success",
      IsActive: true,
    }),
    locked: false,
    actions: () => (
      <div className="flex justify-end mr-2 items-center h-full">
        <button
          type="button"
          onClick={() => alert("click 👀")}
          className="px-3 py-1.5 rounded-md border text-sm"
        >
          Test button
        </button>
      </div>
    ),
  },
};
