import { UserMeta } from "@entities/user/model/types";
import { cookies } from "next/headers";

export async function getToken() {
  const cookieStore = await cookies();
  const data = cookieStore.get("jwt");
  return data?.value;
}

export async function readUserMeta(): Promise<UserMeta | null> {
  const store = await cookies();
  const raw = store.get("user_meta")?.value;
  if (!raw) return null;

  try {
    const json = Buffer.from(raw, "base64url").toString("utf8");
    return JSON.parse(json) as UserMeta;
  } catch {
    return null;
  }
}
