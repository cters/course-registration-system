import * as React from "react";
import s from "./box.module.css";
import { cn } from "@shared/utils/cn";

type BoxProps = {
  as?: React.ElementType;
  ref?: React.ComponentPropsWithRef<any>["ref"];

  header?: React.ReactNode;
  title?: React.ReactNode;
  subtitle?: React.ReactNode;
  icon?: React.ReactNode;
  actions?: React.ReactNode;
  hideHeader?: boolean;

  variant?: "elevated" | "outline" | "ghost" | "tonal";
  size?: "sm" | "md" | "lg";
  padded?: boolean;

  // Slots class override
  className?: string;
  headerClassName?: string;
  contentClassName?: string;
  footerClassName?: string;

  // Optional footer
  footer?: React.ReactNode;

  children?: React.ReactNode;
} & Omit<
  React.ComponentPropsWithoutRef<any>,
  "as" | "ref" | "children" | "className"
>;

export default function Box({
  as,
  ref,
  header,
  title,
  subtitle,
  icon,
  actions,
  hideHeader,

  variant = "elevated",
  size = "md",
  padded = true,

  className,
  headerClassName,
  contentClassName,
  footerClassName,

  footer,
  children,
  ...rest
}: BoxProps) {
  const Comp = (as ?? "div") as any;

  const showHeader =
    !hideHeader && (header || title || subtitle || icon || actions);

  return (
    <Comp
      ref={ref}
      className={cn(s.box, className)}
      data-variant={variant}
      data-size={size}
      {...rest}
    >
      {showHeader && (
        <div className={cn(s.box_header, headerClassName)}>
          {icon && <div className={s.icon}>{icon}</div>}
          <div className={s.headText}>
            {title ? (
              <div className={s.title}>{title}</div>
            ) : (
              header && <div className={s.title}>{header}</div>
            )}
            {subtitle && <div className={s.subtitle}>{subtitle}</div>}
          </div>

          {actions && <div className={s.actions}>{actions}</div>}
        </div>
      )}

      <div
        className={cn(s.box_content, padded ? s.padded : "", contentClassName)}
      >
        {children}
      </div>

      {footer && <div className={cn(s.footer, footerClassName)}>{footer}</div>}
    </Comp>
  );
}
