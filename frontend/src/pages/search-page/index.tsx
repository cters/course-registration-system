import { Card } from "@shared/ui/card";
import Box from "@shared/ui/box";
import { readUserMeta } from "@entities/user";

import Link from "next/link";
import { notFound } from "next/navigation";
import { ApiErr } from "@shared/api/types";
import {
  regisClassesQueryOptions,
  RegisSSEListener,
} from "@features/registration/view-registration-classes";
import { dehydrate, HydrationBoundary } from "@tanstack/react-query";
import { getQueryClient } from "@shared/lib/get-query-client";
import { RegistrationClassesSection } from "./ui/registration-classes-section";
import { SearchSection } from "./ui/search-section";

export default async function SearchPage({ dotId }: { dotId: string }) {
  const meta = await readUserMeta();
  const userId = meta?.id;

  const queryClient = getQueryClient();

  await queryClient.prefetchQuery(
    regisClassesQueryOptions({
      studentID: userId ?? "",
      periodID: dotId,
    })
  );
  return (
    <div className="flex flex-col gap-4">
      <SearchSection dotId={dotId} />

      <Card header={{ title: "Phiếu đăng ký", divider: true }}>
        <HydrationBoundary state={dehydrate(queryClient)}>
          <RegistrationClassesSection studentID={userId} periodID={dotId} />
        </HydrationBoundary>
        <RegisSSEListener studentID={userId ?? ""} periodID={dotId} />
      </Card>
    </div>
  );
}
