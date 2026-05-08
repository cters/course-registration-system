"use client";

import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@shared/lib/cn";

const labelVariants = cva("font-medium leading-none", {
  variants: {
    size: {
      sm: "text-sm",
      md: "text-base",
      lg: "text-lg",
    },
    required: {
      true: "after:content-['*'] after:ml-0.5 after:text-red-600",
    },
    disabled: {
      true: "opacity-70 cursor-not-allowed",
    },
  },
  defaultVariants: {
    size: "sm",
  },
});

export interface LabelProps
  extends
    React.LabelHTMLAttributes<HTMLLabelElement>,
    VariantProps<typeof labelVariants> {}

export const Label = React.forwardRef<HTMLLabelElement, LabelProps>(
  ({ className, size, required, disabled, ...props }, ref) => (
    <label
      ref={ref}
      aria-disabled={disabled || undefined}
      className={cn(labelVariants({ size, required, disabled }), className)}
      {...props}
    />
  ),
);

Label.displayName = "Label";
