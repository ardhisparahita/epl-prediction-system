export interface EvaluationMetadata {
  evaluation_season: string;
  train_rows: number;
  validation_rows: number;
  test_rows: number;
  live_completed_rows_excluded: number;
  feature_count: number;
  feature_columns: string[];
  production_model_version: string;
  class_labels: string[];
}

export interface EvaluationMetric {
  model: string;
  accuracy: number;
  macro_precision: number;
  macro_recall: number;
  macro_f1: number;
  log_loss: number;
}

export interface ConfusionMatrix {
  labels: string[];
  matrix: number[][];
}

export interface EvaluationConfusionMatrices {
  logistic_regression: ConfusionMatrix;
  random_forest: ConfusionMatrix;
}

export interface LogisticRegressionCoefficient {
  feature: string;
  class_a: number;
  class_d: number;
  class_h: number;
}

export interface EvaluationReport {
  metadata: EvaluationMetadata;
  metrics: EvaluationMetric[];
  confusion_matrices: EvaluationConfusionMatrices;
  logistic_regression_coefficients: LogisticRegressionCoefficient[];
}

export const FEATURE_IMPORTANCE_URL = "/api/v1/evaluation/feature-importance";

export async function getEvaluationReport(
  signal?: AbortSignal,
): Promise<EvaluationReport> {
  let response: Response;

  try {
    response = await fetch("/api/v1/evaluation", {
      method: "GET",
      headers: {
        Accept: "application/json",
      },
      signal,
    });
  } catch (error) {
    if (error instanceof Error && error.name === "AbortError") {
      throw error;
    }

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
    const errorPayload = payload as { message?: string };

    throw new Error(
      errorPayload.message ??
        `Gagal mengambil evaluasi model (HTTP ${response.status}).`,
    );
  }

  return payload as EvaluationReport;
}
