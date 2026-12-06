import type { ApiErrorPayload } from "@/types/api";

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "/api/v1";

const BFF_PROXY_BASE_URL = "/app-session/proxy";

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export interface RequestOptions extends Omit<RequestInit, "body"> {
  token?: string;
  onUnauthorized?: () => void;
}

async function handleResponse<T>(
  res: Response,
  onUnauthorized?: () => void
): Promise<T> {
  if (res.status === 401 && onUnauthorized) {
    onUnauthorized();
  }

  if (!res.ok) {
    let message = res.statusText || "Request failed";
    try {
      const data = (await res.json()) as Partial<ApiErrorPayload>;
      if (typeof data.error === "string" && data.error.length > 0) {
        message = data.error;
      }
    } catch {
      // Response body was not JSON; keep HTTP status text.
    }
    throw new ApiError(res.status, message);
  }

  if (res.status === 204) {
    return undefined as T;
  }

  return (await res.json()) as T;
}

function buildHeaders(
  options?: RequestOptions,
  contentType?: string
): HeadersInit {
  const headers: Record<string, string> = {};
  if (contentType) {
    headers["Content-Type"] = contentType;
  }
  if (options?.token) {
    headers["Authorization"] = `Bearer ${options.token}`;
  }
  if (options?.headers) {
    const extra = new Headers(options.headers);
    extra.forEach((value, key) => {
      headers[key] = value;
    });
  }
  return headers;
}

export async function apiGet<T>(
  path: string,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    method: "GET",
    headers: buildHeaders(options),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function apiPost<T, B = unknown>(
  path: string,
  body: B,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    method: "POST",
    headers: buildHeaders(options, "application/json"),
    body: JSON.stringify(body),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function apiPatch<T, B = unknown>(
  path: string,
  body: B,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    method: "PATCH",
    headers: buildHeaders(options, "application/json"),
    body: JSON.stringify(body),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function apiDelete<T = void>(
  path: string,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    method: "DELETE",
    headers: buildHeaders(options),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function apiUpload<T>(
  path: string,
  formData: FormData,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    method: "POST",
    headers: buildHeaders(options),
    body: formData,
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function bffGet<T>(
  path: string,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${BFF_PROXY_BASE_URL}${path}`, {
    ...options,
    method: "GET",
    headers: buildHeaders(options),
    cache: "no-store",
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function bffPost<T, B = unknown>(
  path: string,
  body: B,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${BFF_PROXY_BASE_URL}${path}`, {
    ...options,
    method: "POST",
    headers: buildHeaders(options, "application/json"),
    body: JSON.stringify(body),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function bffPut<T, B = unknown>(
  path: string,
  body: B,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${BFF_PROXY_BASE_URL}${path}`, {
    ...options,
    method: "PUT",
    headers: buildHeaders(options, "application/json"),
    body: JSON.stringify(body),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function bffPatch<T, B = unknown>(
  path: string,
  body: B,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${BFF_PROXY_BASE_URL}${path}`, {
    ...options,
    method: "PATCH",
    headers: buildHeaders(options, "application/json"),
    body: JSON.stringify(body),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function bffDelete<T = void>(
  path: string,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${BFF_PROXY_BASE_URL}${path}`, {
    ...options,
    method: "DELETE",
    headers: buildHeaders(options),
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}

export async function bffUpload<T>(
  path: string,
  formData: FormData,
  options?: RequestOptions
): Promise<T> {
  const res = await fetch(`${BFF_PROXY_BASE_URL}${path}`, {
    ...options,
    method: "POST",
    headers: buildHeaders(options),
    body: formData,
  });
  return handleResponse<T>(res, options?.onUnauthorized);
}
