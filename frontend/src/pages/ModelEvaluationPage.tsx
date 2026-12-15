import { useEffect, useState } from "react";
import {
  Activity,
  AlertCircle,
  BarChart3,
  BrainCircuit,
  Database,
  Info,
  LoaderCircle,
  RefreshCw,
  Target,
  TrendingUp,
} from "lucide-react";

import {
  getEvaluationReport,
  FEATURE_IMPORTANCE_URL,
  type EvaluationMetric,
  type EvaluationReport,
  type ConfusionMatrix,
} from "../services/evaluationService";

const modelStyles: Record<string, { color: string; bar: string }> = {
  "Majority baseline": {
    color: "text-slate-400",
    bar: "bg-slate-500",
  },
  "Logistic Regression": {
    color: "text-emerald-400",
    bar: "bg-emerald-400",
  },
  "Random Forest": {
    color: "text-sky-400",
    bar: "bg-sky-400",
  },
};

function formatNumber(value: number) {
  return value.toLocaleString("id-ID");
}

function formatPercentage(value: number) {
  return `${(value * 100).toFixed(2)}%`;
}

function MetricCard({
  title,
  value,
  description,
  icon: Icon,
}: {
  title: string;
  value: string;
  description: string;
  icon: typeof Activity;
}) {
  return (
    <article className="rounded-2xl border border-slate-800 bg-slate-900 p-5">
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm text-slate-400">{title}</p>
        <div className="rounded-xl bg-emerald-500/10 p-2.5 text-emerald-400">
          <Icon size={19} />
        </div>
      </div>

      <p className="mt-3 text-2xl font-bold tabular-nums text-white">{value}</p>

      <p className="mt-1 text-xs text-slate-500">{description}</p>
    </article>
  );
}

function MetricComparison({
  title,
  description,
  metrics,
  metricKey,
}: {
  title: string;
  description: string;
  metrics: EvaluationMetric[];
  metricKey: "accuracy" | "macro_f1";
}) {
  return (
    <article className="rounded-2xl border border-slate-800 bg-slate-900 p-6">
      <h3 className="font-semibold">{title}</h3>
      <p className="mt-1 text-xs text-slate-400">{description}</p>

      <div className="mt-6 space-y-5">
        {metrics.map((metric) => {
          const percentage = metric[metricKey] * 100;
          const style = modelStyles[metric.model] ?? {
            color: "text-slate-400",
            bar: "bg-slate-500",
          };

          return (
            <div key={metric.model}>
              <div className="mb-2 flex flex-wrap justify-between gap-2 text-sm">
                <span className={style.color}>{metric.model}</span>
                <span className="font-semibold tabular-nums text-white">
                  {percentage.toFixed(2)}%
                </span>
              </div>

              <div className="h-3 overflow-hidden rounded-full bg-slate-800">
                <div
                  className={`h-full rounded-full transition-all ${style.bar}`}
                  style={{
                    width: `${Math.max(0, Math.min(100, percentage))}%`,
                  }}
                />
              </div>
            </div>
          );
        })}
      </div>
    </article>
  );
}

function MetricsTable({ metrics }: { metrics: EvaluationMetric[] }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full min-w-[750px] text-left">
        <thead className="bg-slate-950/70">
          <tr className="text-xs uppercase tracking-wider text-slate-500">
            <th className="px-5 py-4">Model</th>
            <th className="px-5 py-4 text-right">Accuracy</th>
            <th className="px-5 py-4 text-right">Macro Precision</th>
            <th className="px-5 py-4 text-right">Macro Recall</th>
            <th className="px-5 py-4 text-right">Macro F1</th>
            <th className="px-5 py-4 text-right">Log Loss</th>
          </tr>
        </thead>

        <tbody>
          {metrics.map((metric) => {
            const style = modelStyles[metric.model];

            return (
              <tr
                key={metric.model}
                className="border-t border-slate-800 text-sm transition hover:bg-slate-800/30"
              >
                <td
                  className={`whitespace-nowrap px-5 py-4 font-semibold ${
                    style?.color ?? "text-white"
                  }`}
                >
                  {metric.model}
                </td>

                <td className="px-5 py-4 text-right tabular-nums text-white">
                  {formatPercentage(metric.accuracy)}
                </td>

                <td className="px-5 py-4 text-right tabular-nums text-slate-300">
                  {formatPercentage(metric.macro_precision)}
                </td>

                <td className="px-5 py-4 text-right tabular-nums text-slate-300">
                  {formatPercentage(metric.macro_recall)}
                </td>

                <td className="px-5 py-4 text-right tabular-nums text-white">
                  {formatPercentage(metric.macro_f1)}
                </td>

                <td className="px-5 py-4 text-right tabular-nums text-slate-300">
                  {metric.log_loss.toFixed(4)}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

function ConfusionMatrixCard({
  title,
  description,
  confusion,
}: {
  title: string;
  description: string;
  confusion: ConfusionMatrix;
}) {
  const classNames: Record<string, string> = {
    H: "Home Win",
    D: "Draw",
    A: "Away Win",
  };

  return (
    <article className="rounded-2xl border border-slate-800 bg-slate-900 p-5 sm:p-6">
      <h3 className="font-semibold">{title}</h3>
      <p className="mt-1 text-xs text-slate-400">{description}</p>

      <p className="mt-5 text-center text-xs text-slate-500">
        Predicted class →
      </p>

      <div className="mt-2 overflow-x-auto">
        <table className="mx-auto w-full max-w-[430px] border-separate border-spacing-1.5 text-center">
          <thead>
            <tr>
              <th className="px-2 py-3 text-left text-xs font-medium text-slate-500">
                Actual
              </th>

              {confusion.labels.map((label) => (
                <th
                  key={label}
                  className="px-2 py-3 text-xs font-semibold text-slate-300"
                  title={classNames[label] ?? label}
                >
                  {label}
                </th>
              ))}
            </tr>
          </thead>

          <tbody>
            {confusion.matrix.map((row, rowIndex) => (
              <tr key={confusion.labels[rowIndex]}>
                <th
                  className="whitespace-nowrap px-2 py-3 text-left text-xs font-semibold text-slate-300"
                  title={classNames[confusion.labels[rowIndex]]}
                >
                  {confusion.labels[rowIndex]}
                </th>

                {row.map((value, columnIndex) => {
                  const isCorrect = rowIndex === columnIndex;

                  return (
                    <td
                      key={`${rowIndex}-${columnIndex}`}
                      title={`${classNames[confusion.labels[rowIndex]]}: ${value} predicted as ${classNames[confusion.labels[columnIndex]]}`}
                      className={`rounded-lg px-2 py-4 text-base font-bold tabular-nums sm:text-lg ${
                        isCorrect
                          ? "border border-emerald-500/20 bg-emerald-500/15 text-emerald-300"
                          : "border border-slate-700 bg-slate-950 text-slate-300"
                      }`}
                    >
                      {value}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="mt-5 flex flex-wrap gap-4 text-xs text-slate-400">
        <span className="flex items-center gap-2">
          <span className="h-3 w-3 rounded-sm border border-emerald-500/30 bg-emerald-500/20" />
          Correct prediction
        </span>

        <span className="flex items-center gap-2">
          <span className="h-3 w-3 rounded-sm border border-slate-700 bg-slate-950" />
          Incorrect prediction
        </span>
      </div>
    </article>
  );
}

export default function ModelEvaluationPage() {
  const [report, setReport] = useState<EvaluationReport | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);
  const [imageError, setImageError] = useState(false);

  useEffect(() => {
    const controller = new AbortController();

    async function fetchReport() {
      setIsLoading(true);
      setError("");

      try {
        const result = await getEvaluationReport(controller.signal);
        setReport(result);
      } catch (err) {
        if (err instanceof Error && err.name === "AbortError") {
          return;
        }

        setError(
          err instanceof Error
            ? err.message
            : "Gagal mengambil laporan evaluasi model.",
        );
      } finally {
        if (!controller.signal.aborted) {
          setIsLoading(false);
        }
      }
    }

    fetchReport();

    return () => controller.abort();
  }, [reloadKey]);

  if (isLoading && !report) {
    return (
      <div className="flex min-h-[400px] flex-col items-center justify-center gap-3 text-slate-400">
        <LoaderCircle size={30} className="animate-spin text-emerald-400" />
        <p className="text-sm">Loading model evaluation...</p>
      </div>
    );
  }

  if (error && !report) {
    return (
      <div>
        <div className="rounded-2xl border border-red-500/20 bg-red-500/10 p-6">
          <div className="flex items-start gap-3 text-red-300">
            <AlertCircle size={22} className="mt-0.5 shrink-0" />
            <div>
              <h3 className="font-semibold">Unable to load evaluation</h3>
              <p className="mt-1 text-sm">{error}</p>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setReloadKey((value) => value + 1)}
            className="mt-5 inline-flex items-center gap-2 rounded-lg bg-red-500/15 px-4 py-2 text-sm font-medium text-red-300 transition hover:bg-red-500/25"
          >
            <RefreshCw size={16} />
            Try Again
          </button>
        </div>
      </div>
    );
  }

  if (!report) return null;

  const {
    metadata,
    metrics,
    confusion_matrices,
    logistic_regression_coefficients,
  } = report;

  const logisticRegression = metrics.find(
    (item) => item.model === "Logistic Regression",
  );

  const randomForest = metrics.find((item) => item.model === "Random Forest");

  const bestAccuracy = [...metrics].sort((a, b) => b.accuracy - a.accuracy)[0];

  const bestMacroF1 = [...metrics].sort((a, b) => b.macro_f1 - a.macro_f1)[0];

  return (
    <div className="space-y-8">
      {/* Page Header */}
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="mb-2 text-sm font-medium tracking-wider text-emerald-400">
            MODEL PERFORMANCE
          </p>

          <h2 className="text-3xl font-bold">Model Evaluation</h2>

          <p className="mt-2 max-w-2xl text-sm leading-6 text-slate-400">
            Evaluation results for Logistic Regression and Random Forest,
            compared with the majority baseline model.
          </p>
        </div>

        <button
          type="button"
          onClick={() => setReloadKey((value) => value + 1)}
          disabled={isLoading}
          className="inline-flex items-center justify-center gap-2 rounded-xl border border-slate-700 bg-slate-900 px-4 py-2.5 text-sm font-medium text-slate-300 transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
        >
          <RefreshCw size={16} className={isLoading ? "animate-spin" : ""} />
          Refresh
        </button>
      </div>

      {error && (
        <div
          role="alert"
          className="flex items-start gap-3 rounded-xl border border-amber-500/20 bg-amber-500/10 p-4 text-sm text-amber-300"
        >
          <AlertCircle size={19} className="mt-0.5 shrink-0" />
          <p>{error} Showing the last successfully loaded report.</p>
        </div>
      )}

      {/* Experiment Overview */}
      <section>
        <div className="mb-4 flex items-center gap-3">
          <div className="rounded-xl bg-emerald-500/10 p-3 text-emerald-400">
            <Database size={21} />
          </div>

          <div>
            <h3 className="font-semibold">Experiment Overview</h3>
            <p className="text-xs text-slate-400">
              Dataset distribution and production model information
            </p>
          </div>
        </div>

        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <MetricCard
            title="Training Samples"
            value={formatNumber(metadata.train_rows)}
            description="Used to train the models"
            icon={Database}
          />

          <MetricCard
            title="Validation Samples"
            value={formatNumber(metadata.validation_rows)}
            description="Used for model selection"
            icon={Activity}
          />

          <MetricCard
            title="Testing Samples"
            value={formatNumber(metadata.test_rows)}
            description={`Evaluation season ${metadata.evaluation_season}`}
            icon={Target}
          />

          <MetricCard
            title="Excluded Live Matches"
            value={formatNumber(metadata.live_completed_rows_excluded)}
            description="Not used in retrospective evaluation"
            icon={BarChart3}
          />
        </div>

        <div className="mt-4 rounded-xl border border-slate-800 bg-slate-900 p-5">
          <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
            <div>
              <p className="text-xs uppercase tracking-wider text-slate-500">
                Production Model Version
              </p>
              <p className="mt-1 break-all font-semibold text-emerald-400">
                {metadata.production_model_version}
              </p>
            </div>

            <div className="flex items-center gap-2 text-sm text-slate-400">
              <BrainCircuit size={18} className="text-emerald-400" />
              {metadata.feature_count} prediction features
            </div>
          </div>

          <p className="mt-3 border-t border-slate-800 pt-3 text-xs text-slate-500">
            Evaluation dataset: {metadata.evaluation_season}. The production
            model is versioned separately from the evaluation experiment.
          </p>
        </div>
      </section>

      {/* Performance Metrics */}
      <section>
        <div className="mb-4">
          <h3 className="font-semibold">Performance Metrics</h3>
          <p className="mt-1 text-xs text-slate-400">
            Detailed comparison of all evaluated models
          </p>
        </div>

        <div className="overflow-hidden rounded-2xl border border-slate-800 bg-slate-900">
          <MetricsTable metrics={metrics} />
        </div>

        <div className="mt-4 grid gap-4 xl:grid-cols-2">
          <MetricComparison
            title="Accuracy Comparison"
            description="Proportion of correctly classified test samples"
            metrics={metrics}
            metricKey="accuracy"
          />

          <MetricComparison
            title="Macro F1-Score Comparison"
            description="Balanced harmonic mean of precision and recall across classes"
            metrics={metrics}
            metricKey="macro_f1"
          />
        </div>

        <div className="mt-4 grid gap-4 sm:grid-cols-2">
          {bestAccuracy && (
            <div className="rounded-2xl border border-slate-800 bg-slate-900 p-5">
              <p className="text-sm text-slate-400">Highest Accuracy</p>
              <p className="mt-2 text-xl font-bold text-white">
                {bestAccuracy.model}
              </p>
              <p className="mt-1 text-sm tabular-nums text-emerald-400">
                {formatPercentage(bestAccuracy.accuracy)}
              </p>
            </div>
          )}

          {bestMacroF1 && (
            <div className="rounded-2xl border border-slate-800 bg-slate-900 p-5">
              <p className="text-sm text-slate-400">Highest Macro F1-Score</p>
              <p className="mt-2 text-xl font-bold text-white">
                {bestMacroF1.model}
              </p>
              <p className="mt-1 text-sm tabular-nums text-emerald-400">
                {formatPercentage(bestMacroF1.macro_f1)}
              </p>
            </div>
          )}
        </div>
      </section>

      {/* Confusion Matrices */}
      <section>
        <div className="mb-4">
          <h3 className="font-semibold">Confusion Matrix</h3>
          <p className="mt-1 text-xs text-slate-400">
            Actual class versus predicted class on the test dataset
          </p>
        </div>

        <div className="grid gap-5 xl:grid-cols-2">
          <ConfusionMatrixCard
            title="Logistic Regression"
            description="Classification results across three outcome classes"
            confusion={confusion_matrices.logistic_regression}
          />

          <ConfusionMatrixCard
            title="Random Forest"
            description="Classification results across three outcome classes"
            confusion={confusion_matrices.random_forest}
          />
        </div>

        <p className="mt-3 text-xs text-slate-500">
          H = Home Win, D = Draw, A = Away Win. Diagonal cells represent correct
          classifications; other cells represent misclassifications.
        </p>
      </section>

      {/* Model Interpretation */}
      <section>
        <div className="mb-4">
          <h3 className="font-semibold">Model Interpretation</h3>
          <p className="mt-1 text-xs text-slate-400">
            Feature importance and Logistic Regression coefficients
          </p>
        </div>

        <div className="grid gap-5 xl:grid-cols-2">
          {/* Random Forest Feature Importance */}
          <article className="min-w-0 rounded-2xl border border-slate-800 bg-slate-900 p-5 sm:p-6">
            <div className="flex items-start gap-3">
              <div className="rounded-xl bg-sky-500/10 p-3 text-sky-400">
                <TrendingUp size={21} />
              </div>

              <div>
                <h3 className="font-semibold">Random Forest</h3>
                <p className="mt-1 text-xs text-slate-400">
                  Feature Importance
                </p>
              </div>
            </div>

            {imageError ? (
              <div className="mt-6 rounded-xl border border-amber-500/20 bg-amber-500/5 p-5 text-sm text-amber-300">
                Feature importance image could not be loaded.
              </div>
            ) : (
              <div className="mt-5 flex min-h-64 items-center justify-center rounded-xl bg-white p-3">
                <img
                  src={FEATURE_IMPORTANCE_URL}
                  alt="Random Forest feature importance from the final experiment"
                  loading="lazy"
                  onError={() => setImageError(true)}
                  className="h-auto max-h-[440px] w-full object-contain"
                />
              </div>
            )}

            <p className="mt-4 text-xs leading-5 text-slate-500">
              The chart is taken directly from the saved Random Forest
              experiment report.
            </p>
          </article>

          {/* Logistic Regression Coefficients */}
          <article className="min-w-0 rounded-2xl border border-slate-800 bg-slate-900 p-5 sm:p-6">
            <div className="flex items-start gap-3">
              <div className="rounded-xl bg-emerald-500/10 p-3 text-emerald-400">
                <BrainCircuit size={21} />
              </div>

              <div>
                <h3 className="font-semibold">Logistic Regression</h3>
                <p className="mt-1 text-xs text-slate-400">
                  Model Coefficients by Class
                </p>
              </div>
            </div>

            <div className="mt-5 overflow-x-auto">
              <table className="w-full min-w-[410px] text-left">
                <thead>
                  <tr className="border-b border-slate-800 text-xs uppercase text-slate-500">
                    <th className="px-3 py-3">Feature</th>
                    <th className="px-3 py-3 text-right">Away (A)</th>
                    <th className="px-3 py-3 text-right">Draw (D)</th>
                    <th className="px-3 py-3 text-right">Home (H)</th>
                  </tr>
                </thead>

                <tbody>
                  {logistic_regression_coefficients.map((coefficient) => (
                    <tr
                      key={coefficient.feature}
                      className="border-b border-slate-800/70 text-xs hover:bg-slate-800/30"
                    >
                      <td className="whitespace-nowrap px-3 py-3 font-medium text-slate-300">
                        {coefficient.feature}
                      </td>

                      {[
                        coefficient.class_a,
                        coefficient.class_d,
                        coefficient.class_h,
                      ].map((value, index) => (
                        <td
                          key={index}
                          className={`px-3 py-3 text-right tabular-nums ${
                            value > 0
                              ? "text-emerald-400"
                              : value < 0
                                ? "text-red-400"
                                : "text-slate-400"
                          }`}
                        >
                          {value.toFixed(4)}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="mt-4 flex flex-wrap gap-4 text-xs text-slate-500">
              <span className="text-emerald-400">Positive coefficient</span>
              <span className="text-red-400">Negative coefficient</span>
            </div>
          </article>
        </div>
      </section>

      {/* Interpretation Note */}
      <div className="flex items-start gap-3 rounded-2xl border border-amber-500/20 bg-amber-500/5 p-5">
        <Info size={20} className="mt-0.5 shrink-0 text-amber-400" />

        <div className="text-sm leading-6 text-slate-400">
          <p className="font-semibold text-amber-300">
            Evaluation Interpretation
          </p>

          <p className="mt-1">
            Both machine learning models achieve higher Macro F1-Score than the
            majority baseline, while their Accuracy is lower than the baseline.
            Therefore, model performance should be interpreted using multiple
            metrics rather than Accuracy alone.
          </p>

          <p className="mt-2">
            Logistic Regression coefficients indicate the direction and
            magnitude of the learned class relationships. They should not be
            interpreted as causal effects.
          </p>
        </div>
      </div>

      <p className="text-xs text-slate-600">
        Evaluation data source: final_test_metrics_2025_2026.csv,
        experiment_summary.json, confusion matrix reports, and saved model
        interpretation artifacts.
      </p>

      {/* Keep model variables referenced for optional future comparison. */}
      <div className="hidden" aria-hidden="true">
        {logisticRegression?.model}
        {randomForest?.model}
      </div>
    </div>
  );
}
