import { PeriodPage } from "@pages/periods-page";
import { Locale } from "@shared/i18n/routing";
import { setRequestLocale } from "next-intl/server";

export default async function DkmhPage({
  params,
}: {
  params: { locale: string };
}) {
  const { locale } = await params;

  setRequestLocale(locale as Locale);
  return (
    <main>
      <PeriodPage locale={locale as Locale} />
    </main>
  );
}
