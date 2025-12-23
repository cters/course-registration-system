import { console } from "inspector";
import { NextResponse, type NextRequest } from "next/server";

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

export function proxy(request: NextRequest) {
  // return NextResponse.redirect(new URL("/home", request.url));
  const url = request.nextUrl;
  const path = url.pathname;

  const isProtected = path === "/dkmh" || path.startsWith("/dkmh/");
  const isAuthRoute = path === "/auth" || path.startsWith("/auth/");

  const valid = hasValidSession(request);
  console.log(
    `Proxying request to ${path}, isProtected: ${isProtected}, isAuthRoute: ${isAuthRoute}, hasValidSession: ${valid}`
  );

  // Protected routes nếu chưa đăng nhập / token hết hạn
  if (isProtected && !valid) {
    const loginUrl = new URL("/auth/login", url);
    loginUrl.searchParams.set("redirectTo", url.href);
    return NextResponse.redirect(loginUrl);
  }

  // Redirect từ /auth nếu đã đăng nhập
  if (isAuthRoute && valid) {
    const dest = url.searchParams.get("redirectTo");
    const target = new URL(dest || "/dkmh", url);
    console.log("Redirecting logged-in user to:", target.href);
    return NextResponse.redirect(target);
  }

  return NextResponse.next();
}

export const config = {
  matcher: [
    "/dkmh",
    "/dkmh/:path*",
    "/auth",
    "/auth/:path*",
    "/api/auth/:path*",
  ],
};
