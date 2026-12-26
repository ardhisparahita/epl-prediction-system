import { clearAccessToken, getAccessToken } from "./authService";

import { SessionExpiredError } from "./datasetService";

export interface DatasetStatistics {
  total_matches: number;
  total_teams: number;
  first_match_date: string | null;
  last_match_date: string | null;
}

interface DatasetStatisticsResponse {
  status: string;
  data: DatasetStatistics;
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

export async function getDatasetStatistics(): Promise<DatasetStatistics> {
  const token = getAccessToken();

  if (!token) {
    throw new SessionExpiredError();
  }

  let response: Response;

  try {
    response = await fetch("/api/v1/admin/dataset/statistics", {
      method: "GET",
      headers: {
        Authorization: `Bearer ${token}`,
      },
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

  if (response.status === 401 || response.status === 403) {
    clearAccessToken();
    throw new SessionExpiredError();
  }

  if (!response.ok) {
    throw new Error(
      getErrorMessage(
        payload,
        `Gagal mengambil statistik dataset (HTTP ${response.status}).`,
      ),
    );
  }

  if (
    !isObject(payload) ||
    !isObject(payload.data) ||
    typeof payload.data.total_matches !== "number" ||
    typeof payload.data.total_teams !== "number" ||
    !(
      typeof payload.data.first_match_date === "string" ||
      payload.data.first_match_date === null
    ) ||
    !(
      typeof payload.data.last_match_date === "string" ||
      payload.data.last_match_date === null
    )
  ) {
    throw new Error(
      "Format respons statistik dataset dari backend tidak valid.",
    );
  }

  const data = payload.data;

  return {
    total_matches: data.total_matches as number,
    total_teams: data.total_teams as number,
    first_match_date: data.first_match_date as string | null,
    last_match_date: data.last_match_date as string | null,
  };
}
