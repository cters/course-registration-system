import Link from "next/link";
import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { dehydrate, HydrationBoundary } from "@tanstack/react-query";

import Box from "@shared/ui/box";
import Breadcrumb from "@shared/ui/breadcrumb";
import { Button } from "@shared/ui/button";
import { ApiErr } from "@shared/api/types";
import { Locale } from "@shared/i18n/routing";
import { getQueryClient } from "@shared/lib/get-query-client";
import { paths } from "@shared/config/paths";

import { readUserMeta } from "@entities/user";
import { getPeriodById, Period } from "@entities/period";
import { regisClassesQueryOptions } from "@entities/registration";

import { ConnectedRegistrationView } from "@widgets/registration-data-view";
import { ViewSwitch } from "@widgets/registration-data-view/ui/view-switch";

export default async function RegistrationResultPage({
  dotId,
  locale,
}: {
  dotId: string;
  locale: Locale;
}) {
  const t = await getTranslations();
  const period = await getPeriodById(dotId);

  const meta = await readUserMeta();
  const userId = meta?.student_id;

  const queryClient = getQueryClient();

  await queryClient.prefetchQuery(
    regisClassesQueryOptions({
      studentID: userId ?? "",
      periodID: dotId,
    }),
  );

  if (!period || !userId) {
    return notFound();
  }

  return (
    <main>
      <div className="flex flex-row justify-between flex-wrap">
        <Breadcrumb
          items={[
            { label: t("title"), href: paths.home },
            { label: `${period?.data?.period_name}` },
          ]}
          locale={locale}
        />

        <div className="flex flex-row gap-4 items-center flex-wrap">
          <Button
            href={paths.dot(dotId).registration}
            locale={locale}
            variant="primary"
            // className="mb-4"
            as={Link}
          >
            Đăng ký / Hiệu chỉnh môn học
          </Button>
          <ViewSwitch />
        </div>
      </div>
      <Box
        header={`Đăng ký môn học - ${period?.data?.period_name}`}
        className="min-h-full"
      >
        <HydrationBoundary state={dehydrate(queryClient)}>
          <ConnectedRegistrationView
            studentID={userId}
            periodID={dotId}
            locked={true}
            showTimetable
          />
        </HydrationBoundary>
        {/* {subjects.length === 1 ? (
          <p>Chưa có môn nào được đăng ký.</p>
        ) : (
          // <RegistrationResult />
          <h1>Chức năng đang phát triển</h1>
        )} */}
      </Box>
    </main>
  );
}
