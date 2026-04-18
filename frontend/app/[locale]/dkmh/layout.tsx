"use cache";
import { Footer } from "@widgets/footer";
import { Header } from "@widgets/header";
import { setRequestLocale } from "next-intl/server";

export default async function RootLayout({
  children,
  params,
}: LayoutProps<"/[locale]/dkmh">) {
  const { locale } = await params;

  setRequestLocale(locale);
  return (
    <>
      <Header locale={locale} />
      {children}
      <Footer />
    </>
  );
}
