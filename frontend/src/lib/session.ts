import { cookies } from "next/headers";
import type { User } from "@/types/api";

export const SESSION_COOKIE_NAME = "jobboard_token";

export function getBackendBaseUrl(): string {
  return process.env.BACKEND_API_URL ?? "http://127.0.0.1:8080/api/v1";
}

export function buildSessionCookieOptions(isHttps: boolean, maxAge: number) {
  return {
    name: SESSION_COOKIE_NAME,
    httpOnly: true,
    sameSite: "lax" as const,
    path: "/",
    secure: isHttps,
    maxAge,
  };
}

export async function getSession(): Promise<User | null> {
  const cookieStore = await cookies();
  const token = cookieStore.get(SESSION_COOKIE_NAME)?.value;
  if (!token) {
    return null;
  }

  try {
    const res = await fetch(`${getBackendBaseUrl()}/auth/me`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    if (!res.ok) {
      return null;
    }
    return (await res.json()) as User;
  } catch {
    return null;
  }
}
