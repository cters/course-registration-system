import type { Metadata } from "next";
import { Geist, Geist_Mono, Open_Sans } from "next/font/google";
import AppProviders from "./providers";
import ClientSideToastContainer from "@shared/lib/client-toast-container";
import { NextIntlClientProvider, hasLocale } from "next-intl";

// import { getTranslations } from "next-intl/server";
// import { Suspense } from "react";
// import { getUserLocale } from "@shared/i18n/locale";
import { routing } from "@shared/i18n/routing";

import "./globals.css";
import "react-toastify/dist/ReactToastify.css";
// import "antd/dist/antd.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

const openSans = Open_Sans({
  subsets: ["latin"],
  variable: "--font-open-sans", // biến CSS để tiện apply qua Tailwind
  display: "swap", // khuyến nghị để tránh FOIT
});

export const metadata: Metadata = {
  title: "Hệ thống đăng ký môn học trực tuyến - ĐH Bách Khoa TP.HCM",
  description:
    "Hệ thống đăng ký môn học trực tuyến của Đại học Bách Khoa TP.HCM",
};

// export async function generateMetadata(): Promise<Metadata> {
//   const t = await getTranslations();
//   return {
//     // title: `${t("title")} - ĐH Bách Khoa TP.HCM`,
//     title: "Hệ thống đăng ký môn học trực tuyến - ĐH Bách Khoa TP.HCM",
//     // description: t("description"),
//     description:
//       "Hệ thống đăng ký môn học trực tuyến của Đại học Bách Khoa TP.HCM",
//     icons: {
//       icon: "../public/hcmut.png",
//     },
//   };
// }

export function generateStaticParams() {
  return routing.locales.map((locale) => ({ locale }));
}

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    // <html className="">
    //   <body className={`${openSans.variable} antialiased`}>
    //     <Suspense fallback={null}>
    //     <NextIntlClientProviderServer>
    //     <NextIntlClientProvider locale={"vi"}>
    <>
      <AppProviders>{children}</AppProviders>
      <ClientSideToastContainer />
    </>
    //     </NextIntlClientProvider>
    //     </NextIntlClientProviderServer>
    //     </Suspense>
    //   </body>
    // </html>
  );
}

async function NextIntlClientProviderServer({
  children,
}: {
  children: React.ReactNode;
}) {
  // const locale = await getUserLocale();
  return (
    <NextIntlClientProvider locale={"vi"}>{children}</NextIntlClientProvider>
  );
}
