import { clearAccessToken, getAccessToken } from "./authService";

import { SessionExpiredError } from "./datasetService";

export interface DatasetQualityReport {
  total_matches: number;
  missing_hst_records: number;
  missing_ast_records: number;
  incomplete_shot_records: number;
  empty_home_team_names: number;
  empty_away_team_names: number;
  same_team_fixtures: number;
  team_name_variant_groups: number;
  team_name_variant_names: number;
  normalized_duplicate_groups: number;
  normalized_duplicate_records: number;
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function readCount(data: Record<string, unknown>, key: string): number {
  const value = data[key];

  if (typeof value !== "number" || !Number.isSafeInteger(value) || value < 0) {
    throw new Error(`Invalid dataset quality field: ${key}`);
  }

  return value;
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

export async function getDatasetQualityReport(): Promise<DatasetQualityReport> {
  const token = getAccessToken();

  if (!token) {
    throw new SessionExpiredError();
  }

  let response: Response;

  try {
    response = await fetch("/api/v1/admin/dataset/quality", {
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
        `Gagal mengambil laporan Data Quality (HTTP ${response.status}).`,
      ),
    );
  }

  if (!isObject(payload) || !isObject(payload.data)) {
    throw new Error("Format respons Data Quality tidak valid.");
  }

  const data = payload.data;

  return {
    total_matches: readCount(data, "total_matches"),
    missing_hst_records: readCount(data, "missing_hst_records"),
    missing_ast_records: readCount(data, "missing_ast_records"),
    incomplete_shot_records: readCount(data, "incomplete_shot_records"),
    empty_home_team_names: readCount(data, "empty_home_team_names"),
    empty_away_team_names: readCount(data, "empty_away_team_names"),
    same_team_fixtures: readCount(data, "same_team_fixtures"),
    team_name_variant_groups: readCount(data, "team_name_variant_groups"),
    team_name_variant_names: readCount(data, "team_name_variant_names"),
    normalized_duplicate_groups: readCount(data, "normalized_duplicate_groups"),
    normalized_duplicate_records: readCount(
      data,
      "normalized_duplicate_records",
    ),
  };
}
