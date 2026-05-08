import { APIResponse } from "@shared/api/types";
import { AuthResponse } from "@features/auth/login/api/types";
import { NextResponse } from "next/server";
import type { UserMeta } from "@entities/user/model/types";

const API_URL = process.env.NEXT_PUBLIC_API_URL;
const UPSTREAM = `${API_URL}/v1/api/auth/login`;

async function readJsonBody<T = any>(
  req: Request,
): Promise<
  { ok: true; data: T } | { ok: false; code: "EOF" | "INVALID_JSON" }
> {
  const raw = await req.text();
  if (!raw.trim()) return { ok: false, code: "EOF" };
  try {
    return { ok: true, data: JSON.parse(raw) as T };
  } catch {
    return { ok: false, code: "INVALID_JSON" };
  }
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

function extractUserMeta(payload: APIResponse<AuthResponse>): UserMeta | null {
  const u = payload?.data;
  if (!u?.id || !u?.account) return null;

  return {
    id: String(u.id),
    account: u.account,
    name: u.name,
    email: u.email,
    phone: u.phone,
    student_id: u.student_id,
  };
}

function setUserMetaCookie(res: NextResponse, meta: UserMeta) {
  const value = Buffer.from(JSON.stringify(meta), "utf8").toString("base64url");

  res.cookies.set({
    name: "user_meta",
    value,
    path: "/",
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
    httpOnly: false, // nếu muốn JS đọc được. Nếu muốn an toàn hơn thì đổi true.
    maxAge: 60 * 60 * 24 * 7, // 7 ngày (tuỳ bạn)
  });
}

export async function POST(req: Request) {
  const parsed = await readJsonBody(req);
  if (!parsed.ok) {
    const payload =
      parsed.code === "EOF"
        ? { message: "Invalid request data", error: "EOF", status: 400 }
        : {
            message: "Invalid request data",
            error: "Invalid JSON",
            status: 400,
          };
    return NextResponse.json(payload, { status: 400 });
  }
  try {
    const up = await fetch(UPSTREAM, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(parsed.data),
      cache: "no-store",
    });

    const text = await up.text();
    const contentType = up.headers.get("content-type") || "application/json";

    const res = new NextResponse(text, {
      status: up.status,
      headers: { "content-type": contentType },
    });

    if (up.ok && contentType.includes("application/json")) {
      try {
        const json = JSON.parse(text);
        const meta = extractUserMeta(json);
        if (meta) setUserMetaCookie(res, meta);
      } catch {}
    } else {
      res.cookies.set({ name: "user_meta", value: "", path: "/", maxAge: 0 });
    }

    forwardSetCookie(up, res);
    return res;
  } catch (err: any) {
    return NextResponse.json(
      { error: "Bad Gateway", detail: err?.message ?? "Upstream fetch failed" },
      { status: 502 },
    );
  }
}
