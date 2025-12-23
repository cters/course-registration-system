import AuthLayout from "@widgets/auth-layout";
import { Suspense } from "react";

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <Suspense fallback={<div>Loading...</div>}>
      <AuthLayout>{children}</AuthLayout>
    </Suspense>
  );
}
