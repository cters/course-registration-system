import { APIResponse } from "./types";

type RequestOptions = {
  method?: string;
  headers?: Record<string, string>;
  body?: any;
  cookie?: string;
  params?: Record<string, string | number | boolean | undefined | null>;
  cache?: RequestCache;
  next?: NextFetchRequestConfig;
  signal?: AbortSignal;
};

function isApiEnvelope(x: any): x is APIResponse<any> {
  return !!x && typeof x === "object" && typeof x.success === "boolean";
}

export async function fetchApi<T>(
  url: string,
  options: RequestOptions = {},
): Promise<APIResponse<T>> {
  try {
    const {
      method = "GET",
      headers = {},
      body,
      cookie,
      params,
      cache = "no-store",
      next,
      signal,
    } = options;

    const hasRevalidate = typeof next?.revalidate === "number";

    const res = await fetch(url, {
      method,
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
        ...headers,
        // ...(cookieHeader ? { Cookie: cookieHeader } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
      credentials: "include",
      ...(hasRevalidate ? { next } : { cache: cache ?? "no-store", next }),
      signal,
    });

    const httpStatus = res.status;

    let json: any = null;
    let text: string | null = null;

    try {
      json = await res.json();
    } catch {
      try {
        text = await res.text();
      } catch {
        text = null;
      }
    }

    if (json && isApiEnvelope(json)) {
      const meta = { ...(json.metadata ?? {}), http_status: httpStatus };

      return { ...json, metadata: meta } as APIResponse<T>;
    }

    if (!res.ok) {
      const message =
        (typeof json?.error?.message === "string" && json.error.message) ||
        (typeof json?.message === "string" && json.message) ||
        (typeof json?.err === "string" && json.err) ||
        (typeof json?.error === "string" && json.error) ||
        text ||
        `HTTP ${res.status}`;

      return {
        success: false,
        metadata: { http_status: httpStatus },
        error: {
          code: "HTTP_ERROR",
          message,
          details: json ?? text ?? null,
        },
      };
    }

    // ---- OK but not envelope -> wrap into envelope ----
    return {
      success: true,
      data: (json ?? (text as any)) as T,
    };
  } catch (e: any) {
    if (e.name === "AbortError") {
      throw e;
    }

    return {
      success: false,
      error: {
        code: "NETWORK_ERROR",
        message:
          e?.message ??
          "Không thể kết nối đến máy chủ. Vui lòng kiểm tra mạng và thử lại.",
        details: e,
      },
    };
  }
}

export const api = {
  get<T>(url: string, options?: RequestOptions): Promise<APIResponse<T>> {
    return fetchApi<T>(url, { ...options, method: "GET" });
  },
  post<T>(
    url: string,
    body?: any,
    options?: RequestOptions,
  ): Promise<APIResponse<T>> {
    return fetchApi<T>(url, { ...options, method: "POST", body });
  },
  put<T>(
    url: string,
    body?: any,
    options?: RequestOptions,
  ): Promise<APIResponse<T>> {
    return fetchApi<T>(url, { ...options, method: "PUT", body });
  },
  patch<T>(
    url: string,
    body?: any,
    options?: RequestOptions,
  ): Promise<APIResponse<T>> {
    return fetchApi<T>(url, { ...options, method: "PATCH", body });
  },
  delete<T>(url: string, options?: RequestOptions): Promise<APIResponse<T>> {
    return fetchApi<T>(url, { ...options, method: "DELETE" });
  },
};
