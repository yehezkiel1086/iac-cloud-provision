import { NextRequest, NextResponse } from "next/server";
import {
  buildSessionCookieOptions,
  getBackendBaseUrl,
  SESSION_COOKIE_NAME,
} from "@/lib/session";
import type { User } from "@/types/api";

export async function GET(req: NextRequest) {
  const token = req.cookies.get(SESSION_COOKIE_NAME)?.value;
  if (!token) {
    return NextResponse.json({ user: null }, { status: 401 });
  }

  try {
    const backendRes = await fetch(`${getBackendBaseUrl()}/auth/me`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });

    if (!backendRes.ok) {
      const isHttps =
        req.headers.get("x-forwarded-proto") === "https" ||
        req.nextUrl.protocol === "https:";
      const res = NextResponse.json({ user: null }, { status: 401 });
      res.cookies.set({ ...buildSessionCookieOptions(isHttps, 0), value: "" });
      return res;
    }

    const user = (await backendRes.json()) as User;
    return NextResponse.json({ user }, { status: 200 });
  } catch {
    return NextResponse.json(
      { error: "authentication service unavailable" },
      { status: 502 }
    );
  }
}
