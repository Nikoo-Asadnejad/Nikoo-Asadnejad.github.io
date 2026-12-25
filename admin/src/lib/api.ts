let token = "";
let refreshPromise: Promise<void> | undefined;
const cookieActions = new Set(["/auth/login", "/auth/refresh", "/auth/logout"]);
export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public requestId?: string,
  ) {
    super(message);
  }
}
async function authLock<T>(work: () => Promise<T>): Promise<T> {
  if (navigator.locks)
    return await navigator.locks.request("portfolio-auth", work);
  return work();
}
async function cookieRequest(path: string, body?: unknown) {
  return authLock(async () => {
    // Bootstrap inside the cross-tab lock so the proof matches the current cookie.
    const proof = await fetch("/api/v1/admin/auth/csrf", {
      credentials: "include",
      cache: "no-store",
    });
    if (!proof.ok)
      throw new ApiError(proof.status, "Unable to initialize sign-in.");
    const { csrfToken } = await proof.json();
    return fetch("/api/v1/admin" + path, {
      method: "POST",
      credentials: "include",
      cache: "no-store",
      headers: {
        "X-CSRF-Token": csrfToken,
        ...(body === undefined ? {} : { "Content-Type": "application/json" }),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  });
}
async function result<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    const messages: Record<number, string> = {
      409: "This record changed. Your input has been kept. Reload the latest version before saving again.",
      428: "The record version is missing. Reload the latest version before saving.",
      429: "Too many requests. Please wait before trying again.",
      503: "The service is temporarily unavailable. Your input has been kept.",
    };
    throw new ApiError(
      response.status,
      messages[response.status] ||
        error.message ||
        `Request failed (${response.status}).`,
      error.requestId,
    );
  }
  return response.status === 204 ? (undefined as T) : response.json();
}
export async function refresh() {
  if (!refreshPromise)
    refreshPromise = (async () => {
      try {
        token = (
          await result<{ accessToken: string }>(
            await cookieRequest("/auth/refresh"),
          )
        ).accessToken;
      } catch (error) {
        token = "";
        throw error;
      }
    })().finally(() => {
      refreshPromise = undefined;
    });
  return refreshPromise;
}
export async function restoreSession() {
  if (!token) await refresh();
}
export async function request<T>(
  path: string,
  method = "GET",
  body?: unknown,
  version?: number,
  options: { signal?: AbortSignal } = {},
): Promise<T> {
  if (cookieActions.has(path)) {
    const value = await result<T & { accessToken?: string }>(
      await cookieRequest(path, body),
    );
    if (path === "/auth/login") token = value.accessToken || "";
    if (path === "/auth/logout") token = "";
    return value;
  }
  async function send() {
    const headers: Record<string, string> = {};
    if (token) headers.Authorization = `Bearer ${token}`;
    if (version !== undefined) headers["If-Match"] = `"${version}"`;
    if (body !== undefined)
      headers["Content-Type"] =
        body instanceof File ? body.type : "application/json";
    return fetch("/api/v1/admin" + path, {
      method,
      headers,
      credentials: "include",
      cache: "no-store",
      signal: options.signal,
      body:
        body === undefined
          ? undefined
          : body instanceof File
            ? body
            : JSON.stringify(body),
    });
  }
  let response = await send();
  if (response.status === 401) {
    await refresh();
    response = await send();
  }
  const value = await result<T>(response);
  if (path === "/auth/password" || path === "/auth/logout-all") token = "";
  return value;
}
