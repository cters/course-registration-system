export const USER_ID_KEY = "user_id";

function base64UrlToBase64(input: string) {
  // base64url -> base64 (thêm padding nếu thiếu)
  let str = input.replace(/-/g, "+").replace(/_/g, "/");
  const pad = str.length % 4;
  if (pad) str += "=".repeat(4 - pad);
  return str;
}

function getCookie(name: string): string | null {
  if (typeof document === "undefined") return null;
  const part = document.cookie
    .split("; ")
    .find((c) => c.startsWith(`${name}=`));
  return part ? decodeURIComponent(part.split("=").slice(1).join("=")) : null;
}

export function getUserIdClient(): string | null {
  if (typeof window === "undefined") return null;

  const ls = localStorage.getItem(USER_ID_KEY);
  if (ls && ls.trim()) return ls;

  const meta = getCookie("user_meta");
  if (!meta) return null;

  try {
    const jsonStr = atob(base64UrlToBase64(meta));
    const obj = JSON.parse(jsonStr);
    const id = obj?.student_id;
    return id != null ? String(id) : null;
  } catch {
    return null;
  }
}
