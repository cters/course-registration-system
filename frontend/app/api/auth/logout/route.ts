// app/api/auth/logout/route.ts

import { NextResponse } from "next/server";

const API_URL = process.env.NEXT_PUBLIC_API_URL;
const UPSTREAM = `${API_URL}/v1/api/auth/logout`;

const AUTH_COOKIE = process.env.NEXT_PUBLIC_AUTH_COOKIE ?? "auth_token";
const USER_META_COOKIE = "user_meta";

type LogoutResponse = {
  success: boolean;
  data: {
    message: string | null;
  } | null;
  metadata: {
    request_id: string | null;
    timestamp: string | null;
    service: string | null;
    version: string | null;
  } | null;
};

function createFallbackLogoutResponse(params: {
  success: boolean;
  message: string | null;
  metadata?: LogoutResponse["metadata"];
}): LogoutResponse {
  return {
    success: params.success,
    data: {
      message: params.message,
    },
    metadata: params.metadata ?? {
      request_id: null,
      timestamp: null,
      service: null,
      version: null,
    },
  };
}

function forwardSetCookie(up: Response, res: NextResponse) {
  const anyHeaders = up.headers as any;

  if (typeof anyHeaders.getSetCookie === "function") {
    const list: string[] = anyHeaders.getSetCookie();
    for (const c of list) res.headers.append("set-cookie", c);
    return;
  }

  const single = up.headers.get("set-cookie");
  if (single) res.headers.append("set-cookie", single);
}

function clearLocalAuthCookies(res: NextResponse) {
  res.cookies.set({
    name: USER_META_COOKIE,
    value: "",
    path: "/",
    maxAge: 0,
  });

  res.cookies.set({
    name: AUTH_COOKIE,
    value: "",
    path: "/",
    httpOnly: true,
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
    maxAge: 0,
  });
}

export async function POST(req: Request) {
  try {
    const cookie = req.headers.get("cookie");

    const headers: HeadersInit = {
      Accept: "application/json",
    };

    if (cookie) {
      headers.Cookie = cookie;
    }

    const up = await fetch(UPSTREAM, {
      method: "POST",
      headers,
      cache: "no-store",
    });

    const text = await up.text();
    const contentType = up.headers.get("content-type") || "application/json";

    /**
     * Nếu BE trả JSON thật thì forward y nguyên body của BE.
     * Nếu BE trả empty body thì mới dùng fallback cùng shape.
     */
    const body =
      text ||
      JSON.stringify(
        createFallbackLogoutResponse({
          success: up.ok,
          message: up.ok ? "Logout successful" : "Logout failed",
        }),
      );

    const res = new NextResponse(body, {
      status: up.status,
      headers: {
        "content-type": text ? contentType : "application/json",
        "Cache-Control": "no-store",
      },
    });

    forwardSetCookie(up, res);
    clearLocalAuthCookies(res);

    return res;
  } catch (err: any) {
    const res = NextResponse.json(
      createFallbackLogoutResponse({
        success: false,
        message: err?.message ?? "Upstream fetch failed",
      }),
      {
        status: 502,
        headers: {
          "Cache-Control": "no-store",
        },
      },
    );

    clearLocalAuthCookies(res);

    return res;
  }
}
