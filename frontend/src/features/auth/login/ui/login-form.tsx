"use client";

import NextLink from "next/link";
import { useSearchParams } from "next/navigation";

import { Button } from "@shared/ui/button";
import { Form, Input } from "@shared/ui/form";
import { paths } from "@shared/config/paths";
import { useLogin } from "../model/use-login";
import { loginInputSchema } from "../model/schema";
import { useLocale } from "next-intl";

type LoginFormProps = {
  onSuccess: () => void;
};

export const LoginForm = ({ onSuccess }: LoginFormProps) => {
  const login = useLogin({
    onSuccess,
  });

  const searchParams = useSearchParams();
  const redirectTo = searchParams?.get("redirectTo");

  const locale = useLocale();
  return (
    <div>
      <Form
        onSubmit={(values) => {
          login.mutate(values);
        }}
        schema={loginInputSchema}
      >
        {({ register, formState }) => (
          <>
            <Input
              type="email"
              label="Tên tài khoản"
              error={formState.errors["email"]}
              registration={register("email")}
            />
            <Input
              type="password"
              label="Mật khẩu"
              error={formState.errors["password"]}
              registration={register("password")}
            />
            <div className="mt-3">
              <Button
                isLoading={login.isPending}
                type="submit"
                className="w-full"
              >
                Log in
              </Button>
            </div>
          </>
        )}
      </Form>
      <div className="mt-2 flex items-center justify-end">
        <div className="text-sm">
          <NextLink
            href={paths.auth.register(locale, redirectTo)}
            className="font-medium text-blue-600 hover:text-blue-500"
          >
            Register
          </NextLink>
        </div>
      </div>
    </div>
  );
};
