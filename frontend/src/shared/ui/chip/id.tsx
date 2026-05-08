import styles from "./chip.module.css";
import { Chip } from "./chip";

export function IdChip({ text }: { text: string }) {
  return (
    // <div className={[styles.id, styles.chip].join(" ")}>
    //   <p className="font-open-sans font-bold text-sm">{text}</p>
    // </div>

    <Chip variant="id" size="lg">
      {text}
    </Chip>
  );
}
