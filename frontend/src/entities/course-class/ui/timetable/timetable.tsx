"use client";
import useIsMobile from "@shared/lib/hooks/useMediaQuery";
import { useTranslations } from "next-intl";

import styles from "./style.module.css";

export const DAY_KEYS = [
  "days.mon",
  "days.tue",
  "days.wed",
  "days.thu",
  "days.fri",
  "days.sat",
  "days.sun",
];

export function Timetable({ children }: { children?: React.ReactNode }) {
  const t = useTranslations("schedule");
  const isMobile = useIsMobile();

  return (
    <table className={styles.timetable}>
      <colgroup>
        <col style={{ width: "8%" }} />
        <col style={{ width: "13%" }} />
        <col style={{ width: "13%" }} />
        <col style={{ width: "13%" }} />
        <col style={{ width: "13%" }} />
        <col style={{ width: "13%" }} />
        <col style={{ width: "13%" }} />
        <col style={{ width: "13%" }} />
      </colgroup>

      <thead>
        <tr>
          <th>{t(`period${isMobile ? "_short" : ""}`)}</th>
          {DAY_KEYS.map((item, index) => (
            <th key={index}>{t(`${item}${isMobile ? "_short" : ""}`)}</th>
          ))}
        </tr>
      </thead>

      <tbody>{children}</tbody>
    </table>
  );
}
