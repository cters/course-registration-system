import { Card } from "@shared/ui/card";
import Box from "@shared/ui/box";
import { readUserMeta } from "@entities/user";

import Link from "next/link";
import { notFound } from "next/navigation";
import { ApiErr } from "@shared/api/types";
import { regisClassesQueryOptions } from "@entities/registration";
import { dehydrate, HydrationBoundary } from "@tanstack/react-query";
import { getQueryClient } from "@shared/lib/get-query-client";
import { RegistrationClassesSection } from "./ui/registration-classes-section";
import { SearchSection } from "./ui/search-section";
import { RegistrationSyncProvider } from "@entities/registration/ui/registration-sync-provider";

export default async function SearchPage({ dotId }: { dotId: string }) {
  const meta = await readUserMeta();
  const userId = meta?.student_id;

  const queryClient = getQueryClient();

  await queryClient.prefetchQuery(
    regisClassesQueryOptions({
      studentID: userId?.trim() ?? "",
      periodID: dotId.trim(),
    }),
  );
  return (
    <div className="flex flex-col gap-4">
      <RegistrationSyncProvider studentID={userId} periodID={dotId} />
      <SearchSection dotId={dotId} />

      <Card header={{ title: "Phiếu đăng ký", divider: true }}>
        <HydrationBoundary state={dehydrate(queryClient)}>
          <RegistrationClassesSection studentID={userId} periodID={dotId} />
        </HydrationBoundary>
      </Card>
    </div>
  );
}
