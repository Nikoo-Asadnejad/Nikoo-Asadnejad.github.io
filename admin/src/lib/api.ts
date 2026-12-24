let token = "";
let csrf = "";
let refreshPromise: Promise<void> | undefined;
export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}
async function proof() {
  if (!csrf) {
    const response = await fetch("/api/v1/admin/auth/csrf", {
      cache: "no-store",
      credentials: "include",
    });
    if (!response.ok)
      throw new ApiError(response.status, "Unable to initialize sign-in.");
    csrf = (await response.json()).csrfToken;
  }
}
export async function refresh() {
  if (!refreshPromise)
    refreshPromise = (async () => {
      const rotate = async () => {
        await proof();
        const response = await fetch("/api/v1/admin/auth/refresh", {
          method: "POST",
          credentials: "include",
          headers: { "X-CSRF-Token": csrf },
          cache: "no-store",
        });
        if (!response.ok) {
          token = "";
          throw new ApiError(response.status, "Please sign in again.");
        }
        token = (await response.json()).accessToken;
      };
      if (navigator.locks)
        await navigator.locks.request("portfolio-refresh", rotate);
      else await rotate();
    })().finally(() => {
      refreshPromise = undefined;
    });
  return refreshPromise;
}
export async function request<T>(
  path: string,
  method = "GET",
  body?: unknown,
  version?: number,
  retry = true,
): Promise<T> {
  const auth = path.startsWith("/auth/");
  if (auth && method === "POST") await proof();
  const headers: Record<string, string> = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (version) headers["If-Match"] = `"${version}"`;
  if (auth && method === "POST") headers["X-CSRF-Token"] = csrf;
  if (body !== undefined)
    headers["Content-Type"] =
      body instanceof File ? body.type : "application/json";
  const response = await fetch("/api/v1/admin" + path, {
    method,
    headers,
    credentials: "include",
    cache: "no-store",
    body:
      body === undefined
        ? undefined
        : body instanceof File
          ? body
          : JSON.stringify(body),
  });
  if (response.status === 401 && !auth && retry) {
    await refresh();
    return request(path, method, body, version, false);
  }
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw new ApiError(
      response.status,
      response.status === 409
        ? "This record changed. Reload the latest version before saving again. Your input has been kept."
        : error.message || `Request failed (${response.status}).`,
    );
  }
  const result = response.status === 204 ? undefined : await response.json();
  if (path === "/auth/login") token = result.accessToken;
  if (path === "/auth/logout" || path === "/auth/password") token = "";
  return result as T;
}
