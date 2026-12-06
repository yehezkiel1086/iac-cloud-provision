import { NextRequest, NextResponse } from "next/server";
import { getBackendBaseUrl, SESSION_COOKIE_NAME } from "@/lib/session";

async function proxyRequest(
  req: NextRequest,
  context: { params: Promise<{ path: string[] }> }
) {
  const token = req.cookies.get(SESSION_COOKIE_NAME)?.value;
  if (!token) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401 });
  }

  const { path } = await context.params;
  const targetUrl = `${getBackendBaseUrl()}/${path.join("/")}${req.nextUrl.search}`;

  const headers = new Headers();
  headers.set("Authorization", `Bearer ${token}`);
  const contentType = req.headers.get("content-type");
  if (contentType) {
    headers.set("Content-Type", contentType);
  }

  const hasBody = req.method !== "GET" && req.method !== "HEAD";
  const body = hasBody ? await req.arrayBuffer() : undefined;

  try {
    const backendRes = await fetch(targetUrl, {
      method: req.method,
      headers,
      body,
      cache: "no-store",
    });

    const respHeaders = new Headers();
    const respCT = backendRes.headers.get("content-type");
    if (respCT) {
      respHeaders.set("Content-Type", respCT);
    }
    const respDisp = backendRes.headers.get("content-disposition");
    if (respDisp) {
      respHeaders.set("Content-Disposition", respDisp);
    }

    if (backendRes.status === 204) {
      return new NextResponse(null, { status: 204, headers: respHeaders });
    }

    const respBody = await backendRes.arrayBuffer();
    return new NextResponse(respBody, {
      status: backendRes.status,
      headers: respHeaders,
    });
  } catch {
    return NextResponse.json(
      { error: "backend service unavailable" },
      { status: 502 }
    );
  }
}

export const GET = proxyRequest;
export const POST = proxyRequest;
export const PUT = proxyRequest;
export const PATCH = proxyRequest;
export const DELETE = proxyRequest;
