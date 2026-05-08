import { useLocale, useMessages, useTranslations } from "next-intl";

/**
 * Storybook không chạy môi trường RSC đúng chuẩn của Next.js,
 * nên mock các hàm server bằng client hooks.
 */

export const getLocale = async () => useLocale();

export const getMessages = async () => useMessages();

export const getTranslations = async (arg?: any) => {
  const namespace =
    typeof arg === "string"
      ? arg
      : arg && typeof arg === "object"
        ? arg.namespace
        : undefined;

  // eslint-disable-next-line react-hooks/rules-of-hooks
  return useTranslations(namespace);
};
