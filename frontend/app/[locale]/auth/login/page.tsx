"use client";

import { useSearchParams } from "next/navigation";

import { paths } from "@shared/config/paths";
import { useRouter } from "@shared/i18n/navigation";

import { LoginForm } from "@features/auth/login/ui/login-form";

const LoginPage = () => {
  const router = useRouter();
  const searchParams = useSearchParams();
  const redirectTo = searchParams?.get("redirectTo");

  return (
    <LoginForm
      onSuccess={() =>
        router.replace(
          `${redirectTo ? `${decodeURIComponent(redirectTo)}` : paths.home}`,
        )
      }
    />
  );
};

export default LoginPage;
