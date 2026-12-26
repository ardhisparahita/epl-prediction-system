import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  AlertCircle,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Database,
  RefreshCw,
  ShieldAlert,
  Users,
} from "lucide-react";
import { useNavigate } from "react-router";

import { useAuth } from "../../contexts/AuthContext";
import { SessionExpiredError } from "../../services/datasetService";
import {
  getDatasetStatistics,
  type DatasetStatistics,
} from "../../services/datasetStatisticsService";
import {
  getMatches,
  type Match,
  type MatchFilters,
  type MatchPagination,
} from "../../services/matchService";

const numberFormatter = new Intl.NumberFormat("id-ID");

function formatDate(value: string | null): string {
  if (!value) return "No data";

  const date = new Date(`${value}T00:00:00`);

  if (Number.isNaN(date.getTime())) return value;

  return new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(date);
}

function StatCard({
  title,
  value,
  description,
  icon: Icon,
}: {
  title: string;
  value: string;
  description: string;
  icon: typeof Database;
}) {
  return (
    <div className="rounded-xl border border-slate-800 bg-slate-900 p-5">
      <div className="mb-4 flex items-center justify-between">
        <p className="text-sm text-slate-400">{title}</p>

        <div className="rounded-lg bg-emerald-500/10 p-2 text-emerald-400">
          <Icon size={20} />
        </div>
      </div>

      <p className="text-2xl font-bold text-slate-100 tabular-nums">{value}</p>

      <p className="mt-2 text-xs text-slate-500">{description}</p>
    </div>
  );
}

export default function DatasetOverview() {
  const fromDateRef = useRef<HTMLInputElement>(null);
  const toDateRef = useRef<HTMLInputElement>(null);
  const navigate = useNavigate();
  const { logout } = useAuth();

  const [statistics, setStatistics] = useState<DatasetStatistics | null>(null);
  const [statisticsLoading, setStatisticsLoading] = useState(true);
  const [statisticsError, setStatisticsError] = useState("");
  const [statisticsReload, setStatisticsReload] = useState(0);

  const [matches, setMatches] = useState<Match[]>([]);
  const [pagination, setPagination] = useState<MatchPagination | null>(null);
  const [matchesLoading, setMatchesLoading] = useState(true);
  const [matchesError, setMatchesError] = useState("");

  const [teamInput, setTeamInput] = useState("");
  const [fromInput, setFromInput] = useState("");
  const [toInput, setToInput] = useState("");

  const [filters, setFilters] = useState<MatchFilters>({
    page: 1,
    limit: 10,
  });

  // Load dataset statistics.
  useEffect(() => {
    let active = true;

    async function loadStatistics() {
      setStatisticsLoading(true);
      setStatisticsError("");

      try {
        const result = await getDatasetStatistics();

        if (active) {
          setStatistics(result);
        }
      } catch (error) {
        if (!active) return;

        if (error instanceof SessionExpiredError) {
          logout();
          navigate("/admin/login", { replace: true });
          return;
        }

        setStatisticsError(
          error instanceof Error
            ? error.message
            : "Failed to load dataset statistics.",
        );
      } finally {
        if (active) {
          setStatisticsLoading(false);
        }
      }
    }

    void loadStatistics();

    return () => {
      active = false;
    };
  }, [statisticsReload]);

  // Load match records with filters and pagination.
  useEffect(() => {
    const controller = new AbortController();

    async function loadMatches() {
      setMatchesLoading(true);
      setMatchesError("");

      try {
        const result = await getMatches(filters, controller.signal);

        setMatches(result.data);
        setPagination(result.pagination);
      } catch (error) {
        if (error instanceof Error && error.name === "AbortError") {
          return;
        }

        setMatchesError(
          error instanceof Error
            ? error.message
            : "Failed to retrieve match records.",
        );
      } finally {
        if (!controller.signal.aborted) {
          setMatchesLoading(false);
        }
      }
    }

    void loadMatches();

    return () => {
      controller.abort();
    };
  }, [filters]);

  function handleFilterSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    setFilters({
      team: teamInput.trim() || undefined,
      from: fromInput || undefined,
      to: toInput || undefined,
      page: 1,
      limit: 10,
    });
  }

  function handleResetFilters() {
    setTeamInput("");
    setFromInput("");
    setToInput("");

    setFilters({
      page: 1,
      limit: 10,
    });
  }

  function openDatePicker(input: HTMLInputElement | null) {
    if (!input) return;

    const dateInput = input as HTMLInputElement & {
      showPicker?: () => void;
    };

    try {
      if (typeof dateInput.showPicker === "function") {
        dateInput.showPicker();
      } else {
        input.focus();
      }
    } catch {
      input.focus();
    }
  }

  function handlePageChange(page: number) {
    setFilters((current) => ({
      ...current,
      page,
    }));
  }

  return (
    <div className="space-y-8">
      {/* Dataset Statistics */}
      <section>
        <div className="mb-4 flex items-center justify-between">
          <div>
            <h3 className="text-lg font-semibold">Dataset Overview</h3>

            <p className="mt-1 text-sm text-slate-400">
              Summary of historical match data stored in the database.
            </p>
          </div>

          <button
            type="button"
            onClick={() => setStatisticsReload((value) => value + 1)}
            disabled={statisticsLoading}
            aria-label="Refresh dataset statistics"
            className="rounded-lg border border-slate-700 p-2 text-slate-400 transition hover:bg-slate-800 hover:text-white disabled:opacity-50"
          >
            <RefreshCw
              size={18}
              className={statisticsLoading ? "animate-spin" : ""}
            />
          </button>
        </div>

        {statisticsError && (
          <div
            role="alert"
            className="mb-4 flex items-start gap-3 rounded-lg border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-400"
          >
            <AlertCircle size={19} className="mt-0.5 shrink-0" />
            <p>{statisticsError}</p>
          </div>
        )}

        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <StatCard
            title="Total Matches"
            value={
              statisticsLoading
                ? "..."
                : statistics
                  ? numberFormatter.format(statistics.total_matches)
                  : "-"
            }
            description="Total completed matches"
            icon={Database}
          />

          <StatCard
            title="Unique Teams"
            value={
              statisticsLoading
                ? "..."
                : statistics
                  ? numberFormatter.format(statistics.total_teams)
                  : "-"
            }
            description="Distinct home and away teams"
            icon={Users}
          />

          <StatCard
            title="First Match"
            value={
              statisticsLoading
                ? "..."
                : statistics
                  ? formatDate(statistics.first_match_date)
                  : "-"
            }
            description="Earliest match date"
            icon={CalendarDays}
          />

          <StatCard
            title="Last Match"
            value={
              statisticsLoading
                ? "..."
                : statistics
                  ? formatDate(statistics.last_match_date)
                  : "-"
            }
            description="Latest match date"
            icon={CalendarDays}
          />
        </div>
      </section>

      {/* Match Records */}
      <section className="rounded-xl border border-slate-800 bg-slate-900">
        <div className="border-b border-slate-800 p-6">
          <h3 className="text-lg font-semibold">Match Records</h3>

          <p className="mt-1 text-sm text-slate-400">
            Browse and filter historical match records.
          </p>
        </div>

        {/* Filters */}
        <form
          onSubmit={handleFilterSubmit}
          className="grid gap-4 border-b border-slate-800 p-6 sm:grid-cols-2 xl:grid-cols-4"
        >
          <div>
            <label
              htmlFor="filter-team"
              className="mb-2 block text-sm font-medium text-slate-300"
            >
              Team
            </label>

            <input
              id="filter-team"
              type="text"
              value={teamInput}
              onChange={(event) => setTeamInput(event.target.value)}
              placeholder="Enter team name"
              className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-white outline-none placeholder:text-slate-600 focus:border-emerald-500"
            />
          </div>

          <div>
            <label
              htmlFor="filter-from"
              className="mb-2 block text-sm font-medium text-slate-300"
            >
              From Date
            </label>

            <div className="relative">
              <input
                ref={fromDateRef}
                id="filter-from"
                type="date"
                value={fromInput}
                onChange={(event) => setFromInput(event.target.value)}
                style={{ colorScheme: "dark" }}
                className="date-input w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2.5 pr-11 text-sm text-white outline-none focus:border-emerald-500"
              />

              <button
                type="button"
                onClick={() => openDatePicker(fromDateRef.current)}
                aria-label="Open start date calendar"
                className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 transition hover:text-emerald-400"
              >
                <CalendarDays size={19} />
              </button>
            </div>
          </div>

          <div>
            <label
              htmlFor="filter-to"
              className="mb-2 block text-sm font-medium text-slate-300"
            >
              To Date
            </label>

            <div className="relative">
              <input
                ref={toDateRef}
                id="filter-to"
                type="date"
                value={toInput}
                onChange={(event) => setToInput(event.target.value)}
                style={{ colorScheme: "dark" }}
                className="date-input w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2.5 pr-11 text-sm text-white outline-none focus:border-emerald-500"
              />

              <button
                type="button"
                onClick={() => openDatePicker(toDateRef.current)}
                aria-label="Open end date calendar"
                className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 transition hover:text-emerald-400"
              >
                <CalendarDays size={19} />
              </button>
            </div>
          </div>

          <div className="flex items-end gap-2">
            <button
              type="submit"
              className="flex-1 rounded-lg bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-slate-950 transition hover:bg-emerald-400"
            >
              Apply Filters
            </button>

            <button
              type="button"
              onClick={handleResetFilters}
              className="rounded-lg border border-slate-700 px-4 py-2.5 text-sm text-slate-300 transition hover:bg-slate-800"
            >
              Reset
            </button>
          </div>
        </form>

        {/* Error */}
        {matchesError && (
          <div
            role="alert"
            className="m-6 flex items-start gap-3 rounded-lg border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-400"
          >
            <AlertCircle size={19} className="mt-0.5 shrink-0" />
            <p>{matchesError}</p>
          </div>
        )}

        {/* Table */}
        <div className="overflow-x-auto">
          <table className="w-full min-w-[650px] text-left text-sm">
            <thead className="bg-slate-950/60 text-xs uppercase tracking-wider text-slate-500">
              <tr>
                <th className="px-6 py-4 font-medium">Date</th>
                <th className="px-6 py-4 font-medium">Home Team</th>
                <th className="px-6 py-4 text-center font-medium">Score</th>
                <th className="px-6 py-4 font-medium">Away Team</th>
              </tr>
            </thead>

            <tbody className="divide-y divide-slate-800">
              {matchesLoading ? (
                <tr>
                  <td
                    colSpan={4}
                    className="px-6 py-12 text-center text-slate-400"
                  >
                    Loading match records...
                  </td>
                </tr>
              ) : matches.length === 0 ? (
                <tr>
                  <td
                    colSpan={4}
                    className="px-6 py-12 text-center text-slate-500"
                  >
                    No match records found.
                  </td>
                </tr>
              ) : (
                matches.map((match: Match) => (
                  <tr
                    key={match.id}
                    className="transition hover:bg-slate-800/40"
                  >
                    <td className="whitespace-nowrap px-6 py-4 text-slate-400">
                      {formatDate(match.date)}
                    </td>

                    <td className="px-6 py-4 font-medium text-slate-200">
                      {match.home_team}
                    </td>

                    <td className="whitespace-nowrap px-6 py-4 text-center">
                      <span className="rounded-md bg-slate-800 px-3 py-1.5 font-semibold tabular-nums text-white">
                        {match.home_goals} - {match.away_goals}
                      </span>
                    </td>

                    <td className="px-6 py-4 font-medium text-slate-200">
                      {match.away_team}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        <div className="flex flex-col gap-3 border-t border-slate-800 p-5 sm:flex-row sm:items-center sm:justify-between">
          <p className="text-sm text-slate-500">
            {pagination
              ? `Showing ${
                  pagination.total === 0
                    ? 0
                    : (pagination.page - 1) * pagination.limit + 1
                }–${Math.min(
                  pagination.page * pagination.limit,
                  pagination.total,
                )} of ${numberFormatter.format(pagination.total)} matches`
              : "Loading pagination..."}
          </p>

          <div className="flex items-center justify-end gap-3">
            <button
              type="button"
              disabled={matchesLoading || !pagination || pagination.page <= 1}
              onClick={() => handlePageChange((pagination?.page ?? 1) - 1)}
              aria-label="Previous page"
              className="rounded-lg border border-slate-700 p-2 text-slate-300 transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-30"
            >
              <ChevronLeft size={18} />
            </button>

            <span className="text-sm tabular-nums text-slate-400">
              Page {pagination?.page ?? 0} of {pagination?.total_pages ?? 0}
            </span>

            <button
              type="button"
              disabled={
                matchesLoading ||
                !pagination ||
                pagination.page >= pagination.total_pages
              }
              onClick={() => handlePageChange((pagination?.page ?? 0) + 1)}
              aria-label="Next page"
              className="rounded-lg border border-slate-700 p-2 text-slate-300 transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-30"
            >
              <ChevronRight size={18} />
            </button>
          </div>
        </div>
      </section>
    </div>
  );
}
