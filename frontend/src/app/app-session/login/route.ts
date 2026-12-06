import { NextRequest, NextResponse } from "next/server";
import {
  buildSessionCookieOptions,
  getBackendBaseUrl,
} from "@/lib/session";
import type { AuthResponse, ApiErrorPayload } from "@/types/api";

export async function POST(req: NextRequest) {
  let body: unknown;
  try {
    body = await req.json();
  } catch {
    return NextResponse.json({ error: "invalid JSON body" }, { status: 400 });
  }

  try {
    const backendRes = await fetch(`${getBackendBaseUrl()}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });

    const data = (await backendRes.json()) as Partial<AuthResponse & ApiErrorPayload>;
    if (!backendRes.ok || !data.access_token || !data.user) {
      return NextResponse.json(
        { error: data.error ?? "invalid credentials" },
        { status: backendRes.status || 401 }
      );
    }

    const isHttps =
      req.headers.get("x-forwarded-proto") === "https" ||
      req.nextUrl.protocol === "https:";
    const maxAge = typeof data.expires_in === "number" ? data.expires_in : 900;

    const response = NextResponse.json({ user: data.user }, { status: 200 });
    response.cookies.set({
      ...buildSessionCookieOptions(isHttps, maxAge),
      value: data.access_token,
    });
    return response;
  } catch {
    return NextResponse.json(
      { error: "authentication service unavailable" },
      { status: 502 }
    );
  }
}
