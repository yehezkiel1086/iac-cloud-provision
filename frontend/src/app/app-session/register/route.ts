import { NextRequest, NextResponse } from "next/server";
import { getBackendBaseUrl } from "@/lib/session";
import type { ApiErrorPayload, User } from "@/types/api";

export async function POST(req: NextRequest) {
  let body: unknown;
  try {
    body = await req.json();
  } catch {
    return NextResponse.json({ error: "invalid JSON body" }, { status: 400 });
  }

  try {
    const backendRes = await fetch(`${getBackendBaseUrl()}/auth/register`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });

    const data = (await backendRes.json()) as Partial<User & ApiErrorPayload>;
    if (!backendRes.ok) {
      return NextResponse.json(
        { error: data.error ?? "registration failed" },
        { status: backendRes.status }
      );
    }

    return NextResponse.json({ user: data }, { status: 201 });
  } catch {
    return NextResponse.json(
      { error: "authentication service unavailable" },
      { status: 502 }
    );
  }
}
