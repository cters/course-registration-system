import styles from "./segmented.module.css";
import { InputHTMLAttributes, PropsWithChildren } from "react";

type Props = PropsWithChildren<
  InputHTMLAttributes<HTMLInputElement> & { id: string; name: string }
>;

export function SegmentedToggle({ id, name, children, ...rest }: Props) {
  return (
    <>
      <input
        className={styles.srOnly}
        type="radio"
        id={id}
        name={name}
        {...rest}
      />
      <label className={styles.option} htmlFor={id}>
        {children}
      </label>
    </>
  );
}
