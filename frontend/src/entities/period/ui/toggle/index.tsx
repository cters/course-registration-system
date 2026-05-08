import { SegmentedToggle } from "@shared/ui/toggle/segmented";
import styles from "./toggle.module.css";

export function OpenStateToggle() {
  return (
    <fieldset
      className={styles.wrapper}
      role="radiogroup"
      aria-label="Lọc đợt đăng ký"
    >
      <SegmentedToggle id="open" name="status" defaultChecked>
        Đang mở
      </SegmentedToggle>
      <SegmentedToggle id="pending" name="status">
        Sắp mở
      </SegmentedToggle>
      <SegmentedToggle id="all" name="status">
        Tất cả
      </SegmentedToggle>
    </fieldset>
  );
}
