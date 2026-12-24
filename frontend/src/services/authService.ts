export interface LoginCredentials {
  email: string;
  password: string;
}

export interface LoginResponse {
  access_token: string;
  token_type: string;
}

export const ADMIN_TOKEN_KEY = "admin_access_token";

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function getErrorMessage(payload: unknown, fallback: string): string {
  if (!isObject(payload)) return fallback;

  for (const key of ["message", "error", "detail"]) {
    const value = payload[key];

    if (typeof value === "string" && value.trim()) {
      return value;
    }
  }

  return fallback;
}

export async function loginAdmin(
  credentials: LoginCredentials,
): Promise<LoginResponse> {
  let response: Response;

  try {
    response = await fetch("/api/v1/auth/login", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(credentials),
    });
  } catch {
    throw new Error(
      "Tidak dapat terhubung ke backend. Pastikan Go API berjalan di port 8080.",
    );
  }

  let payload: unknown;

  try {
    payload = await response.json();
  } catch {
    throw new Error("Backend mengirim respons yang tidak dapat dibaca.");
  }

  if (!response.ok) {
    throw new Error(
      getErrorMessage(payload, `Login gagal (HTTP ${response.status}).`),
    );
  }

  if (
    !isObject(payload) ||
    typeof payload.access_token !== "string" ||
    typeof payload.token_type !== "string"
  ) {
    throw new Error("Format respons login dari backend tidak valid.");
  }

  return {
    access_token: payload.access_token,
    token_type: payload.token_type,
  };
}

export function saveAccessToken(token: string): void {
  sessionStorage.setItem(ADMIN_TOKEN_KEY, token);
}

export function getAccessToken(): string | null {
  return sessionStorage.getItem(ADMIN_TOKEN_KEY);
}

export function clearAccessToken(): void {
  sessionStorage.removeItem(ADMIN_TOKEN_KEY);
}
