import { Footer } from "@widgets/footer";
import { Header } from "@widgets/header";
import { Suspense } from "react";

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <>
      <Suspense fallback={<div>Loading...</div>}>
        <Header />
      </Suspense>
      {children}
      <Footer />
    </>
  );
}
