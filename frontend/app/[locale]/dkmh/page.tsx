import { PeriodPage } from "@pages/periods-page";
import { Locale } from "@shared/i18n/routing";
import { setRequestLocale } from "next-intl/server";

export default async function DkmhPage({
  params,
}: {
  params: { locale: Locale };
}) {
  const { locale } = await params;

  setRequestLocale(locale);
  return (
    <main>
      <PeriodPage locale={locale} />
    </main>
  );
}
