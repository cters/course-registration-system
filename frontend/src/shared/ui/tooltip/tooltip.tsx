import * as Tooltip from "@radix-ui/react-tooltip";
import { cn } from "@shared/lib/cn";
import { cva, type VariantProps } from "class-variance-authority";
import React from "react";

const tooltipContentVariants = cva(
  cn(
    "z-50 rounded-md px-2 py-1 text-xs shadow-md",
    "data-[state=delayed-open]:animate-in data-[state=delayed-open]:fade-in",
    "data-[state=closed]:animate-out data-[state=closed]:fade-out",
    "will-change-[transform,opacity]",
  ),
  {
    variants: {
      variant: {
        dark: "bg-black text-white",
        light: "bg-white text-slate-900 border border-slate-200",
      },
      size: {
        sm: "text-[11px] px-2 py-1",
        md: "text-xs px-2.5 py-1.5",
      },
    },
    defaultVariants: {
      variant: "dark",
      size: "md",
    },
  },
);

const tooltipArrowVariants = cva("", {
  variants: {
    variant: {
      dark: "fill-black",
      light: "fill-white",
    },
  },
  defaultVariants: {
    variant: "dark",
  },
});

type AppTooltipProps = VariantProps<typeof tooltipContentVariants> & {
  trigger: React.ReactNode;
  content: React.ReactNode;

  side?: "top" | "right" | "bottom" | "left";
  align?: "start" | "center" | "end";
  sideOffset?: number;
  delayDuration?: number;

  contentClassName?: string;
};

export function AppTooltip({
  trigger,
  content,
  side = "top",
  align = "center",
  sideOffset = 8,
  delayDuration = 200,
  contentClassName = "",
  variant,
  size,
}: AppTooltipProps) {
  return (
    <Tooltip.Provider delayDuration={delayDuration}>
      <Tooltip.Root>
        <Tooltip.Trigger asChild>{trigger}</Tooltip.Trigger>

        <Tooltip.Portal>
          <Tooltip.Content
            side={side}
            align={align}
            sideOffset={sideOffset}
            className={cn(
              tooltipContentVariants({ variant, size }),
              contentClassName,
            )}
          >
            {content}
            <Tooltip.Arrow className={tooltipArrowVariants({ variant })} />
          </Tooltip.Content>
        </Tooltip.Portal>
      </Tooltip.Root>
    </Tooltip.Provider>
  );
}
