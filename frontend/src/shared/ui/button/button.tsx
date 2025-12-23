import { cva, type VariantProps } from "class-variance-authority";
import s from "./button.module.css";
import { cn } from "@shared/utils/cn";
import * as React from "react";

const buttonVariants = cva(s.btn, {
  variants: {
    variant: {
      primary: s.variantPrimary,
      secondary: s.variantSecondary,
      outline: s.variantOutline,
      ghost: s.variantGhost,
      link: s.variantLink,
      destructive: s.variantDestructive,
      transparent: s.variantTransparent,
    },
    size: { sm: s.sizeSm, md: s.sizeMd, lg: s.sizeLg, icon: s.sizeIcon },
    shape: {
      rounded: s.shapeRounded,
      pill: s.shapePill,
      square: s.shapeSquare,
    },
    block: { true: s.block },
    elevated: { true: s.elevated },
    hover: { darker: s["btn-darker"], lighter: s["btn-lighter"] },
    icon: { true: s["btn-icon"] },
  },
  defaultVariants: {
    variant: "primary",
    size: "md",
    shape: "rounded",
    hover: "lighter",
  },
});

type ButtonOwnProps = VariantProps<typeof buttonVariants> & {
  isLoading?: boolean;
  loadingText?: React.ReactNode;
  leadingIcon?: React.ReactNode;
  trailingIcon?: React.ReactNode;
  className?: string;
  children?: React.ReactNode;
};

type AsProp<C extends React.ElementType> = {
  as?: C;
  ref?: React.ComponentPropsWithRef<C>["ref"];
};

type PolymorphicProps<C extends React.ElementType, P> = P &
  AsProp<C> &
  Omit<React.ComponentPropsWithoutRef<C>, keyof P | "as" | "ref">;

export function Button<C extends React.ElementType = "button">(
  props: PolymorphicProps<C, ButtonOwnProps>
) {
  const {
    as,
    ref,
    className,
    children,
    variant,
    size,
    shape,
    block,
    elevated,
    hover,

    isLoading,
    loadingText,
    leadingIcon,
    trailingIcon,
    // nếu C = "button" thì có disabled; nếu là "a"/Link thì bị loại khỏi rest
    disabled,
    ...rest
  } = props as PolymorphicProps<any, ButtonOwnProps>;

  const Comp = (as ?? "button") as React.ElementType;
  const isNativeButton = Comp === "button";
  const computedDisabled = Boolean(disabled || isLoading);

  const leading = !isLoading ? withIconClass(leadingIcon) : null;
  const trailing = !isLoading ? withIconClass(trailingIcon) : null;

  return (
    <Comp
      ref={ref}
      className={cn(
        buttonVariants({
          variant,
          size,
          shape,
          block,
          elevated,
          hover,
          icon: Boolean(leadingIcon || trailingIcon),
        }),
        className
      )}
      {...(isNativeButton
        ? { disabled: computedDisabled }
        : {
            "aria-disabled": computedDisabled,
            role: "button",
            tabIndex: computedDisabled ? -1 : (rest as any).tabIndex,
          })}
      aria-busy={isLoading || undefined}
      {...rest}
    >
      {isLoading ? <span className={s.spinner} /> : leading}
      <span>{isLoading && loadingText ? loadingText : children}</span>
      {!isLoading && trailing}
    </Comp>
  );
}

const withIconClass = (node?: React.ReactNode) => {
  if (!node) return null;

  // Nếu là ReactElement (Lucide icon, etc.) => clone và merge className
  if (React.isValidElement(node)) {
    const el = node as React.ReactElement<any>;
    return React.cloneElement(el, {
      className: cn(s.icon, el.props?.className),
      "aria-hidden": el.props?.["aria-hidden"] ?? true,
      focusable: el.props?.focusable ?? false,
    });
  }

  // Nếu user pass string/number/... => bọc wrapper
  return <span className={s.icon}>{node}</span>;
};
