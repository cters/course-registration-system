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
      {/* <SearchSection /> */}
      <Card header={{ title: "Phiếu đăng ký", divider: true }}>
        {/* <div className="flex flex-col gap-4">
          <div className="flex flex-wrap flex-1 gap-x-4 gap-y-2 flex-row">
            <div className="px-2.5 py-1.5 rounded-full bg-[#F1F5F9] text-[#55657F] border-[#E5E9F0] border">
              <p className="font-open-sans font-bold text-xs">
                Tổng số tín chỉ đăng ký: 17.0 (Dự thính: 0)
              </p>
            </div>
            <div className="px-2.5 py-1.5 rounded-full bg-[#F1F5F9] text-[#55657F] border-[#E5E9F0] border">
              <p className="font-open-sans font-bold text-xs">Tổng số môn: 6</p>
            </div>
          </div>

          <CoursesList />
        </div> */}

        <HydrationBoundary state={dehydrate(queryClient)}>
          <RegistrationClassesSection studentID={userId} periodID={dotId} />
        </HydrationBoundary>
        <RegisSSEListener />
      </Card>
    </div>
  );
}
