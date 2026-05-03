import { format } from "date-fns";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { paths } from "@shared/config/paths";
import { Locale } from "@shared/i18n/routing";
import { getUserLocale } from "@shared/i18n/locale";

import Box from "@shared/ui/box";
import { Card } from "@shared/ui/card";
import { Table } from "@shared/ui/table";
import Breadcrumb from "@shared/ui/breadcrumb";
import { getPeriodById, PeriodProvider } from "@entities/period";

export default async function RegistrationCourseLayout({
  children,
  params,
}: Readonly<{
  children: React.ReactNode;
  params: Promise<{ dotId: string; locale: string }>;
}>) {
  // "use cache: private";
  const { dotId, locale } = await params;
  // const period = await getPeriodById(dotId);
  // const locale = await getUserLocale();
  setRequestLocale(locale);

  return (
    <CachedLayout params={{ dotId }} locale={locale as Locale}>
      {children}
    </CachedLayout>
  );
}

async function CachedLayout({
  children,
  params,
  locale,
}: Readonly<{
  children: React.ReactNode;
  params: { dotId: string };
  locale: Locale;
}>) {
  "use cache: private";

  const { dotId } = params;
  const period = await getPeriodById(dotId);
  const t = await getTranslations();

  return (
    <main>
      <div className="h-9 min-h-fit flex items-center">
        <Breadcrumb
          locale={locale}
          items={[
            { label: t("title"), href: paths.home },
            {
              label: `${period?.data?.period_name}`,
              href: paths.dot(dotId).base,
            },
            {
              label: "Đăng ký / Hiệu chỉnh môn học",
            },
          ]}
        />
      </div>

      <Box
        header={`${t("RegistrationPage.title")} - ${period?.data?.period_name}`}
        padded={false}
        contentClassName="px-2 pb-3 flex flex-row"
      >
        <div className="grid grid-cols-[1.15fr_4fr] max-lg:grid-cols-1 gap-2 mt-2">
          <Card
            header={{ title: t("RegistrationPage.schedule-section-title") }}
            className="h-fit"
          >
            <Table
              coloredHeader
              columns={[
                {
                  key: "from",
                  label: t("common.date.from"),
                },
                {
                  key: "to",
                  label: t("common.date.to"),
                },
              ]}
              data={[
                {
                  from: format(period?.data?.start_date ?? "", "dd/MM/yyyy"),
                  to: format(period?.data?.end_date ?? "", "dd/MM/yyyy"),
                },
              ]}
            />
          </Card>
          <PeriodProvider period={period?.data ?? null}>
            {children}
          </PeriodProvider>
        </div>
      </Box>
    </main>
  );
}
