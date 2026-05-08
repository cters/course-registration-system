import { getRequestConfig } from "next-intl/server";
import { hasLocale } from "next-intl";
import { routing } from "./routing";
// import { getUserLocale } from "./locale";

export default getRequestConfig(async ({ requestLocale }) => {
  // const locale = await getUserLocale();
  // const requested = params.locale || locale;
  const requested = await requestLocale;
  const locale = hasLocale(routing.locales, requested)
    ? requested
    : routing.defaultLocale;

  return {
    locale,
    messages: (await import(`./messages/${locale}.json`)).default,
  };
});
