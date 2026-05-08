import styles from "./period.module.css";
import {
  getPeriods,
  TermCard,
  OpenStateToggle,
  groupPeriodsBySemester,
} from "@entities/period";
import { isOk } from "@shared/api/types";
import { Locale } from "@shared/i18n/routing";

function ErrorBox({ message }: { message: string }) {
  return (
    <div className="mt-4 rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-700">
      Không thể tải dữ liệu kỳ học.{" "}
      {message && <span className="ml-1">({message})</span>}
    </div>
  );
}

export async function PeriodPage({ locale }: { locale: Locale }) {
  "use cache";
  const res = await getPeriods();

  if (!isOk(res)) {
    return (
      <section className={styles.period}>
        <OpenStateToggle />
        <ErrorBox message={res?.error.message ?? ""} />
      </section>
    );
  }
  const data = groupPeriodsBySemester(res.data);

  return (
    <section className={styles.period}>
      <OpenStateToggle />
      {data.map((group, index) => (
        <TermCard key={index} semester={group} locale={locale} />
      ))}
    </section>
  );
}
