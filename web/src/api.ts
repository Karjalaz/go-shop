export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export function errorMessage(error: unknown): string {
  return error instanceof Error
    ? error.message
    : "Не удалось выполнить запрос. Попробуйте ещё раз.";
}

export async function api<T = void>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const base = (import.meta.env.VITE_API_URL || "/api").replace(/\/+$/, "");
  let response: Response;
  try {
    response = await fetch(`${base}${path}`, {
      ...init,
      headers,
      // Cookie HttpOnly хранит браузер. JS не читает и не сохраняет её.
      credentials: "include",
    });
  } catch (error) {
    if (init.signal?.aborted) throw error;
    throw new Error("Не удалось связаться с магазином. Проверьте соединение и повторите попытку.");
  }

  if (response.status === 204) return undefined as T;

  const text = await response.text();
  let data: unknown = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    // Например, прокси может вернуть текстовую ошибку вместо JSON.
    if (response.ok) throw new ApiError("Магазин вернул некорректный ответ.", response.status);
  }

  if (!response.ok) {
    const message =
      data && typeof data === "object" && "error" in data && typeof data.error === "string"
        ? data.error
        : `Не удалось выполнить запрос (код ${response.status}). Попробуйте ещё раз.`;
    throw new ApiError(message, response.status);
  }

  return data as T;
}
