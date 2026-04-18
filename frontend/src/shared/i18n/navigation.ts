import { createNavigation } from "next-intl/navigation";
import { routing, type Locale } from "./routing";

export const { Link, redirect, usePathname, useRouter, getPathname } =
  createNavigation(routing);

export function withLocale(locale: Locale, path: string) {
  const normalized = path.startsWith("/") ? path : `/${path}`;
  return locale === routing.defaultLocale
    ? normalized
    : `/${locale}${normalized}`;
}

export function splitLocale(pathname: string) {
  // "/en/dkmh/123" -> { locale:"en", barePath:"/dkmh/123" }
  // "/dkmh"        -> { locale:"vi", barePath:"/dkmh" }
  const parts = pathname.split("/").filter(Boolean);
  const maybeLocale = parts[0];

  if (routing.locales.includes(maybeLocale as any)) {
    const bare = "/" + parts.slice(1).join("/");
    return { locale: maybeLocale, barePath: bare === "/" ? "/" : bare };
  }
  return { locale: routing.defaultLocale, barePath: pathname };
}
