import Box from "@shared/ui/box";
import { readUserMeta } from "@entities/user";
import Breadcrumb from "@shared/ui/breadcrumb";
import { Button } from "@shared/ui/button";

import Link from "next/link";
import { notFound } from "next/navigation";
import { getPeriodById, Period } from "@entities/period";
import { ApiErr } from "@shared/api/types";
import {
  regisClassesQueryOptions,
  ViewRegistrationClassess,
} from "@features/registration/view-registration-classes";
import { dehydrate, HydrationBoundary } from "@tanstack/react-query";
import { getQueryClient } from "@shared/lib/get-query-client";

export default async function RegistrationResultPage({
  dotId,
}: {
  dotId: string;
}) {
  const period = await getPeriodById(dotId);

  const meta = await readUserMeta();
  const userId = meta?.id;

  const queryClient = getQueryClient();

  await queryClient.prefetchQuery(
    regisClassesQueryOptions({
      studentID: userId ?? "",
      periodID: dotId,
    })
  );

  //   const get

  if (!period || !userId) {
    return notFound();
  }

  return (
    <main>
      <div className="flex flex-row justify-between">
        <Breadcrumb
          items={[
            { label: "Đăng ký môn học", href: "/dkmh" },
            { label: `Đợt ${period?.data?.period_name}` },
          ]}
        />
        <Button
          href={`/dkmh/${dotId}/dang-ky`}
          variant="primary"
          // className="mb-4"
          as={Link}
        >
          Đăng ký / Hiệu chỉnh môn học
        </Button>
      </div>
      <Box
        header={`Đăng ký môn học - Đợt ${period?.data?.period_name}`}
        className="min-h-full"
      >
        <HydrationBoundary state={dehydrate(queryClient)}>
          <ViewRegistrationClassess
            studentID={userId}
            periodID={dotId}
            locked={true}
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
