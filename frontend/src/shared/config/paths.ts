import { withLocale } from "@shared/i18n/navigation";
import { type Locale, routing } from "@shared/i18n/routing";

function withQuery(
  path: string,
  query?: Record<string, string | null | undefined>,
) {
  const params = new URLSearchParams();

  if (query) {
    for (const [k, v] of Object.entries(query)) {
      if (v != null && v !== "") params.set(k, encodeURIComponent(v));
    }
  }

  const qs = params.toString();
  return qs ? `${path}?${qs}` : path;
}

export const paths = {
  // home: (locale?: string) =>
  //   withLocale((locale as Locale) ?? routing.defaultLocale, "/dkmh"),
  home: "/dkmh",

  dot: (dotId: string) => {
    const base = `/dkmh/${dotId}`;
    0;
    return {
      base,
      registration: `${base}/dang-ky`,
    };
  },

  // auth: {
  //   register: (redirectTo?: string | null | undefined) =>
  //     withQuery("/auth/register", { redirectTo }),

  //   login: (redirectTo?: string | null | undefined) =>
  //     withQuery("/auth/login", { redirectTo }),
  // },

  auth: {
    register: (locale: string, redirectTo?: string | null | undefined) =>
      withLocale(
        (locale as Locale) ?? routing.defaultLocale,
        withQuery("/auth/register", { redirectTo }),
      ),

    login: (locale: string, redirectTo?: string | null | undefined) =>
      withLocale(
        (locale as Locale) ?? routing.defaultLocale,
        withQuery("/auth/login", { redirectTo }),
      ),
  },
} as const;
