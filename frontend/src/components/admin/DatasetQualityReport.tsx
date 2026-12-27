import { useEffect, useState, type ReactNode } from "react";
import {
  AlertCircle,
  AlertTriangle,
  CheckCircle2,
  ClipboardCheck,
  Copy,
  Database,
  RefreshCw,
  ShieldCheck,
  Users,
  type LucideIcon,
} from "lucide-react";
import { useNavigate } from "react-router";

import { useAuth } from "../../contexts/AuthContext";
import { SessionExpiredError } from "../../services/datasetService";
import {
  getDatasetQualityReport,
  type DatasetQualityReport as QualityReport,
} from "../../services/datasetQualityService";

const numberFormatter = new Intl.NumberFormat("id-ID");

interface MetricCardProps {
  title: string;
  value: number;
  description: string;
  icon: LucideIcon;
}

function MetricCard({
  title,
  value,
  description,
  icon: Icon,
}: MetricCardProps) {
  return (
    <div className="rounded-xl border border-slate-800 bg-slate-900 p-5">
      <div className="mb-4 flex items-center justify-between gap-3">
        <p className="text-sm font-medium text-slate-400">{title}</p>

        <div className="rounded-lg bg-emerald-500/10 p-2 text-emerald-400">
          <Icon size={19} />
        </div>
      </div>

      <p className="text-2xl font-bold tabular-nums text-slate-100">
        {numberFormatter.format(value)}
      </p>

      <p className="mt-2 text-xs text-slate-500">{description}</p>
    </div>
  );
}

interface QualitySectionProps {
  title: string;
  description: string;
  children: ReactNode;
}

function QualitySection({ title, description, children }: QualitySectionProps) {
  return (
    <section>
      <div className="mb-4">
        <h4 className="font-semibold text-slate-200">{title}</h4>
        <p className="mt-1 text-sm text-slate-500">{description}</p>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">{children}</div>
    </section>
  );
}

export default function DatasetQualityReport() {
  const navigate = useNavigate();
  const { logout } = useAuth();

  const [report, setReport] = useState<QualityReport | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  useEffect(() => {
    let active = true;

    async function loadReport() {
      setIsLoading(true);
      setError("");

      try {
        const result = await getDatasetQualityReport();

        if (active) {
          setReport(result);
        }
      } catch (err) {
        if (!active) return;

        if (err instanceof SessionExpiredError) {
          logout();
          navigate("/admin/login", { replace: true });
          return;
        }

        setError(
          err instanceof Error
            ? err.message
            : "Failed to load dataset quality report.",
        );
      } finally {
        if (active) {
          setIsLoading(false);
        }
      }
    }

    void loadReport();

    return () => {
      active = false;
    };
  }, [refreshKey]);

  const hasFindings = report
    ? [
        report.incomplete_shot_records,
        report.empty_home_team_names,
        report.empty_away_team_names,
        report.same_team_fixtures,
        report.team_name_variant_groups,
        report.normalized_duplicate_groups,
      ].some((value) => value > 0)
    : false;

  return (
    <section className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between gap-4">
        <div>
          <h3 className="text-lg font-semibold">Dataset Quality</h3>

          <p className="mt-1 text-sm text-slate-400">
            Validation and data quality analysis for historical matches.
          </p>
        </div>

        <button
          type="button"
          onClick={() => setRefreshKey((value) => value + 1)}
          disabled={isLoading}
          aria-label="Refresh dataset quality report"
          className="rounded-lg border border-slate-700 p-2.5 text-slate-400 transition hover:bg-slate-800 hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
        >
          <RefreshCw size={18} className={isLoading ? "animate-spin" : ""} />
        </button>
      </div>

      {/* Loading */}
      {isLoading && (
        <div className="rounded-xl border border-slate-800 bg-slate-900 p-6 text-sm text-slate-400">
          Loading dataset quality report...
        </div>
      )}

      {/* Error */}
      {error && (
        <div
          role="alert"
          className="flex items-start gap-3 rounded-lg border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-400"
        >
          <AlertCircle size={19} className="mt-0.5 shrink-0" />
          <p>{error}</p>
        </div>
      )}

      {/* Report */}
      {!isLoading && report && (
        <>
          {/* Summary */}
          <div
            className={`flex items-start gap-4 rounded-xl border p-5 ${
              hasFindings
                ? "border-amber-500/30 bg-amber-500/5"
                : "border-emerald-500/30 bg-emerald-500/5"
            }`}
          >
            <div
              className={`rounded-lg p-2 ${
                hasFindings
                  ? "bg-amber-500/10 text-amber-400"
                  : "bg-emerald-500/10 text-emerald-400"
              }`}
            >
              {hasFindings ? (
                <AlertTriangle size={24} />
              ) : (
                <ShieldCheck size={24} />
              )}
            </div>

            <div className="min-w-0 flex-1">
              <h4
                className={`font-semibold ${
                  hasFindings ? "text-amber-400" : "text-emerald-400"
                }`}
              >
                {hasFindings
                  ? "Dataset findings detected"
                  : "No quality findings detected"}
              </h4>

              <p className="mt-1 text-sm text-slate-400">
                {numberFormatter.format(report.total_matches)} match records
                have been analyzed.
              </p>

              <p className="mt-2 text-xs text-slate-500">
                Missing HST and AST values are completeness findings and do not
                automatically make a match invalid.
              </p>
            </div>
          </div>

          {/* Dataset total */}
          <div className="grid gap-4 sm:grid-cols-2">
            <MetricCard
              title="Analyzed Matches"
              value={report.total_matches}
              description="Total records included in this audit"
              icon={Database}
            />

            <div className="rounded-xl border border-slate-800 bg-slate-900 p-5">
              <div className="mb-4 flex items-center justify-between gap-3">
                <p className="text-sm font-medium text-slate-400">
                  Overall Audit Status
                </p>

                <div
                  className={`rounded-lg p-2 ${
                    hasFindings
                      ? "bg-amber-500/10 text-amber-400"
                      : "bg-emerald-500/10 text-emerald-400"
                  }`}
                >
                  {hasFindings ? (
                    <AlertTriangle size={19} />
                  ) : (
                    <ShieldCheck size={19} />
                  )}
                </div>
              </div>

              <span
                className={`inline-flex rounded-full px-3 py-1.5 text-sm font-semibold ${
                  hasFindings
                    ? "bg-amber-500/10 text-amber-400"
                    : "bg-emerald-500/10 text-emerald-400"
                }`}
              >
                {hasFindings ? "Review Required" : "Passed"}
              </span>

              <p className="mt-3 text-xs text-slate-500">
                {hasFindings
                  ? "One or more quality checks require review."
                  : "No findings in the current quality checks."}
              </p>
            </div>
          </div>

          {/* Completeness */}
          <QualitySection
            title="1. Data Completeness"
            description="Checks for missing match statistics."
          >
            <MetricCard
              title="Missing HST"
              value={report.missing_hst_records}
              description="Matches without home shots on target"
              icon={Database}
            />

            <MetricCard
              title="Missing AST"
              value={report.missing_ast_records}
              description="Matches without away shots on target"
              icon={Database}
            />

            <MetricCard
              title="Incomplete Shot Records"
              value={report.incomplete_shot_records}
              description="Matches missing HST or AST"
              icon={AlertTriangle}
            />
          </QualitySection>

          {/* Validity */}
          <QualitySection
            title="2. Data Validity"
            description="Checks for invalid team information and fixtures."
          >
            <MetricCard
              title="Empty Home Team"
              value={report.empty_home_team_names}
              description="Records with blank home team names"
              icon={Users}
            />

            <MetricCard
              title="Empty Away Team"
              value={report.empty_away_team_names}
              description="Records with blank away team names"
              icon={Users}
            />

            <MetricCard
              title="Same-Team Fixtures"
              value={report.same_team_fixtures}
              description="Matches where home and away teams are equivalent after normalization"
              icon={AlertTriangle}
            />
          </QualitySection>

          {/* Consistency */}
          <QualitySection
            title="3. Data Consistency"
            description="Checks for inconsistent team name formatting."
          >
            <MetricCard
              title="Variant Groups"
              value={report.team_name_variant_groups}
              description="Normalized names with multiple written variants"
              icon={Users}
            />

            <MetricCard
              title="Variant Names"
              value={report.team_name_variant_names}
              description="Distinct name variants across those groups"
              icon={AlertTriangle}
            />
          </QualitySection>

          {/* Duplicates */}
          <QualitySection
            title="4. Duplicate Detection"
            description="Checks for potentially duplicated fixtures after name normalization."
          >
            <MetricCard
              title="Duplicate Groups"
              value={report.normalized_duplicate_groups}
              description="Fixture groups with equivalent normalized names"
              icon={Copy}
            />

            <MetricCard
              title="Duplicate Records"
              value={report.normalized_duplicate_records}
              description="Total records belonging to those groups, including original records"
              icon={Database}
            />
          </QualitySection>

          {/* Method note */}
          <div className="rounded-xl border border-slate-800 bg-slate-900 p-5">
            <div className="flex items-start gap-3">
              <CheckCircle2
                size={19}
                className="mt-0.5 shrink-0 text-emerald-400"
              />

              <div>
                <h4 className="text-sm font-semibold text-slate-200">
                  Audit Information
                </h4>

                <p className="mt-2 text-sm leading-relaxed text-slate-400">
                  This report performs read-only checks. It does not modify,
                  merge, or delete match records. Team name variants and
                  normalized duplicate fixtures should be reviewed before
                  applying any data correction.
                </p>
              </div>
            </div>
          </div>
        </>
      )}
    </section>
  );
}
