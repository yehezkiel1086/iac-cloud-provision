import { NextRequest, NextResponse } from "next/server";
import { buildSessionCookieOptions } from "@/lib/session";

export async function POST(req: NextRequest) {
  const isHttps =
    req.headers.get("x-forwarded-proto") === "https" ||
    req.nextUrl.protocol === "https:";

  const response = NextResponse.json({ ok: true }, { status: 200 });
  response.cookies.set({
    ...buildSessionCookieOptions(isHttps, 0),
    value: "",
  });
  return response;
}
