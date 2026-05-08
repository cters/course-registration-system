import { NextResponse, type NextRequest } from "next/server";
import createMiddleware from "next-intl/middleware";
import { routing } from "@shared/i18n/routing";
import { splitLocale } from "@shared/i18n/navigation";
import { paths } from "@shared/config/paths";

const AUTH_COOKIE = process.env.NEXT_PUBLIC_AUTH_COOKIE ?? "auth_token";
const LEEWAY_S = 30;

function parseJwt(token: string): Record<string, any> | null {
  try {
    const [, payloadB64] = token.split(".");
    if (!payloadB64) return null;
    const b64 = payloadB64.replace(/-/g, "+").replace(/_/g, "/");
    const padded = b64.padEnd(b64.length + ((4 - (b64.length % 4)) % 4), "=");
    const json = atob(padded);
    return JSON.parse(json);
  } catch {
    return null;
  }
}

function hasValidSession(req: NextRequest): boolean {
  const token = req.cookies.get(AUTH_COOKIE)?.value;
  if (!token) return false;
  const payload = parseJwt(token);
  if (!payload || typeof payload.exp !== "number") return false;
  const nowS = Math.floor(Date.now() / 1000);
  return payload.exp > nowS + LEEWAY_S;
}

const handleI18nRouting = createMiddleware(routing);

export function proxy(request: NextRequest) {
  const url = request.nextUrl;
  const path = url.pathname;

  if (path === "/api" || path.startsWith("/api/")) {
    return NextResponse.next();
  }

  const { locale, barePath } = splitLocale(path);

  const isProtected = barePath === "/dkmh" || barePath.startsWith("/dkmh/");
  const isAuthRoute = barePath === "/auth" || barePath.startsWith("/auth/");

  const valid = hasValidSession(request);

  // Protected routes nếu chưa đăng nhập / token hết hạn
  if (isProtected && !valid) {
    const loginUrl = new URL(paths.auth.login(locale, url.pathname), url);
    const res = NextResponse.redirect(loginUrl);
    res.headers.set("Cache-Control", "no-store");
    return res;
  }

  // Redirect từ /auth nếu đã đăng nhập
  if (isAuthRoute && valid) {
    const dest = url.searchParams.get("redirectTo");
    const target = new URL(dest || "/dkmh", url);
    console.log("Redirecting logged-in user to:", target.href);
    return NextResponse.redirect(target);
  }

  return handleI18nRouting(request);
}

export const config = {
  matcher: [
    "/:locale(en|vi)/dkmh/:path*",
    "/:locale(en|vi)/auth/:path*",
    "/dkmh",
    "/dkmh/:path*",
    "/auth",
    "/auth/:path*",
    "/api/auth/:path*",
    "/admin",
    "/admin/:path*",
  ],
};
