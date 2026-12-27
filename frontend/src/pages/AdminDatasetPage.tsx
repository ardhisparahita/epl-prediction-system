import { useRef, useState } from "react";
import {
  AlertCircle,
  CheckCircle2,
  Database,
  FileSpreadsheet,
  FileText,
  LoaderCircle,
  UploadCloud,
  X,
} from "lucide-react";
import { useNavigate } from "react-router";

import { useAuth } from "../contexts/AuthContext";
import {
  importDataset,
  MAX_DATASET_FILE_SIZE,
  SessionExpiredError,
  type DatasetImportSummary,
} from "../services/datasetService";

import DatasetOverview from "../components/admin/DatasetOverview";
import DatasetQualityReport from "../components/admin/DatasetQualityReport";

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;

  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export default function AdminDatasetPage() {
  const navigate = useNavigate();
  const { logout } = useAuth();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [isUploading, setIsUploading] = useState(false);
  const [error, setError] = useState("");
  const [summary, setSummary] = useState<DatasetImportSummary | null>(null);

  function handleFileSelection(file?: File) {
    if (!file) return;

    setError("");
    setSummary(null);

    if (!file.name.toLowerCase().endsWith(".csv")) {
      setSelectedFile(null);
      setError("Format file tidak didukung. Silakan pilih file CSV.");
      return;
    }

    if (file.size > MAX_DATASET_FILE_SIZE) {
      setSelectedFile(null);
      setError("Ukuran file melebihi batas maksimal 10 MB.");
      return;
    }

    setSelectedFile(file);
  }

  function handleDrop(event: React.DragEvent<HTMLDivElement>) {
    event.preventDefault();
    setIsDragging(false);

    handleFileSelection(event.dataTransfer.files[0]);
  }

  function handleRemoveFile() {
    setSelectedFile(null);
    setError("");
    setSummary(null);

    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  }

  async function handleImport() {
    if (!selectedFile || isUploading) return;

    setIsUploading(true);
    setError("");
    setSummary(null);

    try {
      const result = await importDataset(selectedFile);

      setSummary(result);
      setSelectedFile(null);

      if (fileInputRef.current) {
        fileInputRef.current.value = "";
      }
    } catch (err) {
      if (err instanceof SessionExpiredError) {
        logout();
        navigate("/admin/login", { replace: true });
        return;
      }

      setError(
        err instanceof Error
          ? err.message
          : "Terjadi kesalahan saat mengimpor dataset.",
      );
    } finally {
      setIsUploading(false);
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold">Dataset Management</h2>

        <p className="mt-2 text-sm text-slate-400">
          Import historical match data into the EPL prediction database.
        </p>
      </div>

      {/* Dataset Overview and Match Records */}
      <DatasetOverview />

      <DatasetQualityReport />

      {/* Upload section */}
      <section className="rounded-xl border border-slate-800 bg-slate-900 p-6">
        <div className="mb-6 flex items-center gap-3">
          <div className="rounded-lg bg-emerald-500/10 p-3 text-emerald-400">
            <Database size={22} />
          </div>

          <div>
            <h3 className="font-semibold">Import Historical Dataset</h3>
            <p className="text-sm text-slate-400">
              Upload match data using a CSV file.
            </p>
          </div>
        </div>

        <input
          ref={fileInputRef}
          type="file"
          accept=".csv,text/csv"
          className="hidden"
          disabled={isUploading}
          onChange={(event) => {
            handleFileSelection(event.currentTarget.files?.[0]);
            event.currentTarget.value = "";
          }}
        />

        {/* Drag and drop area */}
        {!selectedFile ? (
          <div
            onDragEnter={(event) => {
              event.preventDefault();
              setIsDragging(true);
            }}
            onDragOver={(event) => event.preventDefault()}
            onDragLeave={(event) => {
              event.preventDefault();

              if (!event.currentTarget.contains(event.relatedTarget as Node)) {
                setIsDragging(false);
              }
            }}
            onDrop={handleDrop}
            className={`rounded-xl border-2 border-dashed p-8 text-center transition ${
              isDragging
                ? "border-emerald-400 bg-emerald-500/10"
                : "border-slate-700 bg-slate-950 hover:border-slate-500"
            }`}
          >
            <UploadCloud size={36} className="mx-auto mb-4 text-emerald-400" />

            <h4 className="font-semibold text-slate-200">
              Drag and drop your CSV file here
            </h4>

            <p className="mt-2 text-sm text-slate-500">
              or select a file from your computer
            </p>

            <button
              type="button"
              onClick={() => fileInputRef.current?.click()}
              disabled={isUploading}
              className="mt-5 rounded-lg bg-emerald-500 px-5 py-2.5 text-sm font-semibold text-slate-950 transition hover:bg-emerald-400 disabled:opacity-50"
            >
              Browse Files
            </button>

            <p className="mt-4 text-xs text-slate-500">
              CSV format only · Maximum file size 10 MB
            </p>
          </div>
        ) : (
          <div className="flex flex-col gap-4 rounded-xl border border-slate-700 bg-slate-950 p-5 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex min-w-0 items-center gap-3">
              <div className="rounded-lg bg-emerald-500/10 p-3 text-emerald-400">
                <FileSpreadsheet size={24} />
              </div>

              <div className="min-w-0">
                <p className="truncate font-medium text-slate-200">
                  {selectedFile.name}
                </p>

                <p className="text-sm text-slate-500">
                  {formatFileSize(selectedFile.size)}
                </p>
              </div>
            </div>

            <button
              type="button"
              onClick={handleRemoveFile}
              disabled={isUploading}
              aria-label="Remove selected file"
              className="self-end rounded-lg p-2 text-slate-400 transition hover:bg-red-500/10 hover:text-red-400 disabled:opacity-50 sm:self-auto"
            >
              <X size={20} />
            </button>
          </div>
        )}

        {/* Error message */}
        {error && (
          <div
            role="alert"
            className="mt-5 flex items-start gap-3 rounded-lg border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-400"
          >
            <AlertCircle size={19} className="mt-0.5 shrink-0" />
            <p>{error}</p>
          </div>
        )}

        {/* Import button */}
        {selectedFile && (
          <div className="mt-5 flex justify-end">
            <button
              type="button"
              onClick={handleImport}
              disabled={isUploading}
              className="flex items-center gap-2 rounded-lg bg-emerald-500 px-5 py-3 text-sm font-semibold text-slate-950 transition hover:bg-emerald-400 disabled:cursor-not-allowed disabled:opacity-60"
            >
              {isUploading ? (
                <>
                  <LoaderCircle size={18} className="animate-spin" />
                  Importing Dataset...
                </>
              ) : (
                <>
                  <UploadCloud size={18} />
                  Import Dataset
                </>
              )}
            </button>
          </div>
        )}
      </section>

      {/* Import result */}
      {summary && (
        <section
          aria-live="polite"
          className="rounded-xl border border-emerald-500/30 bg-emerald-500/5 p-6"
        >
          <div className="mb-5 flex items-center gap-3">
            <CheckCircle2 size={23} className="text-emerald-400" />

            <div>
              <h3 className="font-semibold text-emerald-400">
                Dataset Import Completed
              </h3>

              <p className="text-sm text-slate-400">
                The CSV file has been processed successfully.
              </p>
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-3">
            <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
              <FileText size={20} className="mb-3 text-slate-400" />

              <p className="text-sm text-slate-400">Total Records</p>

              <p className="mt-1 text-2xl font-bold tabular-nums">
                {summary.total_records.toLocaleString("id-ID")}
              </p>
            </div>

            <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
              <CheckCircle2 size={20} className="mb-3 text-emerald-400" />

              <p className="text-sm text-slate-400">Inserted Records</p>

              <p className="mt-1 text-2xl font-bold text-emerald-400 tabular-nums">
                {summary.inserted_records.toLocaleString("id-ID")}
              </p>
            </div>

            <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
              <Database size={20} className="mb-3 text-amber-400" />

              <p className="text-sm text-slate-400">Skipped Duplicates</p>

              <p className="mt-1 text-2xl font-bold text-amber-400 tabular-nums">
                {summary.skipped_duplicates.toLocaleString("id-ID")}
              </p>
            </div>
          </div>
        </section>
      )}

      {/* Information */}
      <section className="rounded-xl border border-slate-800 bg-slate-900 p-5">
        <h3 className="font-semibold">Import Information</h3>

        <ul className="mt-3 space-y-2 text-sm text-slate-400">
          <li>• Only CSV files are accepted.</li>
          <li>• Maximum upload size is 10 MB.</li>
          <li>• Duplicate matches are automatically skipped.</li>
          <li>• Only administrator accounts can import datasets.</li>
        </ul>
      </section>
    </div>
  );
}
