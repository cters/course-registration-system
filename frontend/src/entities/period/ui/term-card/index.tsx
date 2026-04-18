import { format } from "date-fns";
import { getTranslations } from "next-intl/server";

import styles from "./card.module.css";

import { Locale } from "@shared/i18n/routing";
import { RowLink } from "@shared/ui/table";
import { StatusChip } from "@shared/ui/chip";

import { SemesterGroup } from "../../model/types";

export async function TermCard({
  semester,
  locale,
}: {
  semester: SemesterGroup;
  locale: Locale;
}) {
  const t = await getTranslations({
    locale: locale,
    namespace: "DotPage",
  });

  return (
    <details className={styles.card_term} open>
      <summary className={styles.card_term_summary}>
        {semester.semester_name}
      </summary>
      <table className="w-full text-left text-sm">
        <colgroup>
          <col className="w-[8%]" />
          <col className="w-[50%]" />
          <col className="w-[12.4%]" />
          <col className="w-[12.4%]" />
          <col className="w-[12.3%]" />
        </colgroup>
        <thead>
          <tr>
            <th colSpan={2} className="px-4 py-2.5">
              {t("registration-period")}
            </th>
            <th colSpan={2} className="px-4 py-2.5">
              {t("registration-time")}
            </th>
            <th className="px-4 py-2.5">{t("registration-status")}</th>
          </tr>
        </thead>
        {semester.periods.map((period, index) => {
          return (
            <tbody key={index}>
              <RowLink
                // key={period.periodID}
                key={index}
                href={`/dkmh/${period.period_id}`}
                locale={locale}
                status={period.is_active ? "open" : "closed"}
              >
                <td className="px-4 py-2.5">{period.period_name}</td>
                <td className={`px-4 py-2.5 ${styles.description}`}>
                  {period.period_description}
                </td>
                <td className="px-4 py-2.5" data-label={t("registration-from")}>
                  {format(period.start_date, "dd/MM/yyyy HH:mm")}
                </td>
                <td className="px-4 py-2.5" data-label={t("registration-to")}>
                  {format(period.end_date, "dd/MM/yyyy HH:mm")}
                </td>
                <td className="px-4 py-2.5">
                  <StatusChip status={period.is_active ? "open" : "closed"} />
                </td>
              </RowLink>
            </tbody>
          );
        })}
        {/* <RowLink href="/dkmh/1" status="open">
            <td className="px-4 py-2.5">HK243_D2</td>
            <td className={`px-4 py-2.5 ${styles.description}`}>
              Đăng ký các học phần có nhu cầu học HK1/2025-2026 tất cả diện sinh
              viên - học viên
            </td>
            <td className="px-4 py-2.5" data-label="Mở">
              03/06/2024 10:00
            </td>
            <td className="px-4 py-2.5" data-label="Đóng">
              09/06/2024 15:00
            </td>
            <td className="px-4 py-2.5">
              <StatusChip status="open" />
            </td>
          </RowLink>

          <RowLink href="/dkmh/1" status="closed">
            <td className="px-4 py-2.5">HK243_D2</td>
            <td className={`px-4 py-2.5 ${styles.description}`}>
              Đăng ký các học phần có nhu cầu học HK1/2025-2026 tất cả diện sinh
              viên - học viên
            </td>
            <td className="px-4 py-2.5" data-label="Mở">
              03/06/2024 10:00
            </td>
            <td className="px-4 py-2.5" data-label="Đóng">
              09/06/2024 15:00
            </td>
            <td className="px-4 py-2.5">
              <StatusChip status="closed" />
            </td>
          </RowLink> */}
      </table>
    </details>
  );
}
