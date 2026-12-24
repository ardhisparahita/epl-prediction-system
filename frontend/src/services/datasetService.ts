import { clearAccessToken, getAccessToken } from "./authService";

export interface DatasetImportSummary {
  total_records: number;
  inserted_records: number;
  skipped_duplicates: number;
}

export interface DatasetImportResponse {
  status: string;
  data: DatasetImportSummary;
}

export const MAX_DATASET_FILE_SIZE = 10 * 1024 * 1024;

export class SessionExpiredError extends Error {
  constructor() {
    super("Sesi admin sudah tidak valid. Silakan login kembali.");
    this.name = "SessionExpiredError";
  }
}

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

export async function importDataset(file: File): Promise<DatasetImportSummary> {
  if (!file.name.toLowerCase().endsWith(".csv")) {
    throw new Error("File harus memiliki format CSV.");
  }

  if (file.size > MAX_DATASET_FILE_SIZE) {
    throw new Error("Ukuran file maksimal adalah 10 MB.");
  }

  const token = getAccessToken();

  if (!token) {
    throw new Error("Sesi admin tidak ditemukan. Silakan login kembali.");
  }

  const formData = new FormData();
  formData.append("file", file);

  let response: Response;

  try {
    response = await fetch("/api/v1/admin/dataset/import", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${token}`,
      },
      body: formData,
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

  if (response.status === 401) {
    clearAccessToken();
    throw new SessionExpiredError();
  }

  if (!response.ok) {
    throw new Error(
      getErrorMessage(
        payload,
        `Import dataset gagal (HTTP ${response.status}).`,
      ),
    );
  }

  if (
    !isObject(payload) ||
    !isObject(payload.data) ||
    typeof payload.data.total_records !== "number" ||
    typeof payload.data.inserted_records !== "number" ||
    typeof payload.data.skipped_duplicates !== "number"
  ) {
    throw new Error("Format respons import dataset dari backend tidak valid.");
  }

  return {
    total_records: payload.data.total_records,
    inserted_records: payload.data.inserted_records,
    skipped_duplicates: payload.data.skipped_duplicates,
  };
}
