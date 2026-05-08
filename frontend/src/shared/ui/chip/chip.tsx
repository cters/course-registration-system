import { cva, VariantProps } from "class-variance-authority";
import clsx from "clsx";
import styles from "./chip.module.css";

const chipClasses = cva(styles.chip, {
  variants: {
    variant: {
      default: "bg-white",
      credit: styles.credit,
      id: styles.id,
      status: styles.statusBase,
      enrolled: styles.enrolled,
    },
    size: {
      xl: styles["size-xl"],
      lg: styles["size-lg"],
      md: styles["size-md"],
      sm: styles["size-sm"],
      xs: styles["size-xs"],
    },
    status: {
      none: "",
      open: "",
      closed: "",
      pending: "",
      full: "",
      available: "",
    },
  },
  defaultVariants: { variant: "default", size: "md", status: "none" },
  compoundVariants: [
    { variant: "status", status: "open", className: styles.open },
    { variant: "status", status: "closed", className: styles.closed },
    { variant: "status", status: "pending", className: styles.pending },
    { variant: "enrolled", status: "full", className: styles.full },
    {
      variant: "enrolled",
      status: "available",
      className: styles.available,
    },
  ],
});

export type ChipProps = React.HTMLAttributes<HTMLElement> &
  VariantProps<typeof chipClasses> & { text?: React.ReactNode; as?: any };

export function Chip({
  variant,
  size,
  status,
  as = "div",
  className,
  text,
  children,
  ...rest
}: ChipProps) {
  const Component = as as any;
  const content = children ?? text;
  return (
    <Component
      className={clsx(chipClasses({ variant, size, status }), className)}
      {...rest}
    >
      <p className={styles.chip_text}>{content}</p>
    </Component>
  );
}
