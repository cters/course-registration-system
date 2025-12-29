import Box from "@shared/ui/box";
import { Card } from "@shared/ui/card";
import { Table } from "@shared/ui/table";
import Breadcrumb from "@shared/ui/breadcrumb";
import { getPeriodById, PeriodProvider } from "@entities/period";
import { format } from "date-fns";

export default async function RegistrationCourseLayout({
  children,
  params,
}: Readonly<{
  children: React.ReactNode;
  params: Promise<{ dotId: string }>;
}>) {
  "use cache";
  const { dotId } = await params;
  const period = await getPeriodById(dotId);

  return (
    <main>
      <div className="h-9 min-h-fit flex items-center">
        <Breadcrumb
          items={[
            { label: "Đăng ký môn học", href: "/dkmh" },
            {
              label: `Đợt ${period?.data?.period_name}`,
              href: `/dkmh/${dotId}`,
            },
            {
              label: "Đăng ký / Hiệu chỉnh môn học",
            },
          ]}
        />
      </div>

      <Box
        header={`ĐĂNG KÝ/HIỆU CHỈNH - Đợt ${period?.data?.period_name}`}
        padded={false}
        contentClassName="px-2 pb-3 flex flex-row"
      >
        <div className="grid grid-cols-[1.15fr_4fr] max-lg:grid-cols-1 gap-2 mt-2">
          <Card header={{ title: "Lịch đăng ký" }} className="h-fit">
            <Table
              coloredHeader
              columns={[
                {
                  key: "from",
                  label: "Từ ngày",
                },
                {
                  key: "to",
                  label: "Đến ngày",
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
