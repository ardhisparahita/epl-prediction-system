from __future__ import annotations

import csv
import json
import math
from pathlib import Path
from typing import Any

BASE_DIR = Path(__file__).resolve().parents[2]
DEFAULT_REPORTS_DIR = BASE_DIR / "artifacts" / "reports"

class EvaluationService:
    """Read and provide the saved model evaluation reports."""

    def __init__(self, reports_dir: Path | None = None):
        self.reports_dir = (
            Path(reports_dir)
            if reports_dir is not None
            else DEFAULT_REPORTS_DIR
        )

    @property
    def feature_importance_path(self) -> Path:
        return self.reports_dir / "feature_importance_random_forest.png"

    def _read_csv(self, filename: str) -> tuple[list[str], list[dict[str, str]]]:
        path = self.reports_dir / filename

        if not path.is_file():
            raise FileNotFoundError(f"Evaluation report not found: {path}")

        with path.open("r", encoding="utf-8-sig", newline="") as file:
            reader = csv.DictReader(file)

            if not reader.fieldnames:
                raise ValueError(f"Invalid CSV report: {filename}")

            return reader.fieldnames, list(reader)

    def _read_json(self, filename: str) -> dict[str, Any]:
        path = self.reports_dir / filename

        if not path.is_file():
            raise FileNotFoundError(f"Evaluation report not found: {path}")

        with path.open("r", encoding="utf-8") as file:
            result = json.load(file)

        if not isinstance(result, dict):
            raise ValueError(f"Invalid JSON report: {filename}")

        return result

    @staticmethod
    def _read_finite_float(value: str, field: str) -> float:
        try:
            result = float(value)
        except (TypeError, ValueError) as exc:
            raise ValueError(f"Invalid numeric value for {field}") from exc

        if not math.isfinite(result):
            raise ValueError(f"Non-finite numeric value for {field}")

        return result

    def _read_metrics(self) -> list[dict[str, Any]]:
        _, rows = self._read_csv("final_test_metrics_2025_2026.csv")

        metric_columns = [
            "accuracy",
            "macro_precision",
            "macro_recall",
            "macro_f1",
            "log_loss",
        ]

        result = []

        for row in rows:
            model_name = row.get("model")

            if not model_name:
                raise ValueError("Evaluation metric row has no model name")

            metrics = {"model": model_name}

            for column in metric_columns:
                metrics[column] = self._read_finite_float(
                    row.get(column, ""),
                    column,
                )

            result.append(metrics)

        if not result:
            raise ValueError("Evaluation metrics report is empty")

        return result

    def _read_confusion_matrix(self, filename: str) -> dict[str, Any]:
        fields, rows = self._read_csv(filename)

        actual_column = fields[0]
        predicted_columns = [
            "Predicted_H",
            "Predicted_D",
            "Predicted_A",
        ]

        for column in predicted_columns:
            if column not in fields:
                raise ValueError(
                    f"Missing column {column} in {filename}"
                )

        expected_actual_labels = [
            "Actual_H",
            "Actual_D",
            "Actual_A",
        ]

        matrix = []

        if len(rows) != len(expected_actual_labels):
            raise ValueError(f"Invalid confusion matrix dimensions: {filename}")

        for index, expected_label in enumerate(expected_actual_labels):
            row = rows[index]

            if row.get(actual_column) != expected_label:
                raise ValueError(
                    f"Unexpected actual class in {filename}"
                )

            values = []

            for column in predicted_columns:
                try:
                    value = int(row[column])
                except (TypeError, ValueError) as exc:
                    raise ValueError(
                        f"Invalid confusion matrix value in {filename}"
                    ) from exc

                if value < 0:
                    raise ValueError(
                        f"Negative confusion matrix value in {filename}"
                    )

                values.append(value)

            matrix.append(values)

        return {
            "labels": ["H", "D", "A"],
            "matrix": matrix,
        }

    def _read_logistic_regression_coefficients(
        self,
    ) -> list[dict[str, Any]]:
        _, rows = self._read_csv(
            "logistic_regression_coefficients.csv"
        )

        result = []

        for row in rows:
            feature = row.get("")

            if not feature:
                raise ValueError(
                    "Logistic Regression coefficient row has no feature name"
                )

            result.append({
                "feature": feature,
                "class_a": self._read_finite_float(
                    row.get("class_A", ""),
                    "class_A",
                ),
                "class_d": self._read_finite_float(
                    row.get("class_D", ""),
                    "class_D",
                ),
                "class_h": self._read_finite_float(
                    row.get("class_H", ""),
                    "class_H",
                ),
            })

        return result

    def get_report(self) -> dict[str, Any]:
        summary = self._read_json("experiment_summary.json")

        feature_columns = summary.get("feature_columns")

        if (
            not isinstance(feature_columns, list)
            or not all(isinstance(item, str) for item in feature_columns)
        ):
            raise ValueError("Invalid feature_columns in experiment summary")

        test_rows = summary.get("test_rows")

        return {
            "metadata": {
                "evaluation_season": "2025/2026",
                "train_rows": summary.get("train_rows"),
                "validation_rows": summary.get("validation_rows"),
                "test_rows": test_rows,
                "live_completed_rows_excluded": summary.get(
                    "live_completed_rows_not_used_as_retrospective_live_evaluation"
                ),
                "feature_count": summary.get("feature_count"),
                "feature_columns": feature_columns,
                "production_model_version": summary.get(
                    "production_model_version"
                ),
                "class_labels": ["H", "D", "A"],
            },
            "metrics": self._read_metrics(),
            "confusion_matrices": {
                "logistic_regression": self._read_confusion_matrix(
                    "confusion_matrix_logistic_regression.csv"
                ),
                "random_forest": self._read_confusion_matrix(
                    "confusion_matrix_random_forest.csv"
                ),
            },
            "logistic_regression_coefficients": (
                self._read_logistic_regression_coefficients()
            ),
        }