"use client";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ReactQueryDevtools } from "@tanstack/react-query-devtools";
import * as React from "react";
import { NextIntlClientProvider } from "next-intl";
// import { ErrorBoundary } from 'react-error-boundary';

// import { MainErrorFallback } from '@/components/errors/main';
// import { Notifications } from '@/components/ui/notifications';
import { getQueryClient } from "@shared/lib/get-query-client";
import { ConfigProvider } from "antd";

export default function AppProviders({
  children,
}: {
  children: React.ReactNode;
}) {
  const queryClient = getQueryClient();
  return (
    // <NextIntlClientProvider locale={"vi"} messages={null}>
    <ConfigProvider
      theme={{
        components: {
          Segmented: {
            itemColor: "color-mix(in srgb, var(--brand) 90%, white)",
            itemHoverColor: "var(--brand)",
            itemHoverBg: "var(--seg-hover)",
            itemSelectedBg: "var(--brand)",
            itemSelectedColor: "#fff",
            trackBg: "var(--seg-bg)",
          },
        },
      }}
    >
      <QueryClientProvider client={queryClient}>
        {/* {process.env.DEV && <ReactQueryDevtools />} */}
        <ReactQueryDevtools />
        {/* <Notifications /> */}
        {children}
      </QueryClientProvider>
    </ConfigProvider>
    // </NextIntlClientProvider>
  );
}
