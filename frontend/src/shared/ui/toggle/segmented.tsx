import { cn } from "@shared/lib/cn";
import styles from "./segmented.module.css";
import { InputHTMLAttributes, PropsWithChildren } from "react";

type Props = PropsWithChildren<
  InputHTMLAttributes<HTMLInputElement> & { id: string; name: string }
>;

export function SegmentedToggle({
  id,
  name,
  children,
  className,
  ...rest
}: Props & { className?: string }) {
  return (
    <>
      <input
        className={styles.srOnly} // Dùng style ẩn của shared
        type="radio"
        id={id}
        name={name}
        {...rest}
      />
      <label className={cn(styles.option, className)} htmlFor={id}>
        {children}
      </label>
    </>
  );
}
