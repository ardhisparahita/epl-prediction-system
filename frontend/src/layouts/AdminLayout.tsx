import { Activity, Database, LogOut, ShieldCheck } from "lucide-react";
import { NavLink, Outlet, useNavigate } from "react-router";
import { useAuth } from "../contexts/AuthContext";

export default function AdminLayout() {
  const { logout } = useAuth();
  const navigate = useNavigate();

  function handleLogout() {
    logout();
    navigate("/admin/login", { replace: true });
  }

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 md:flex">
      <aside className="border-b border-slate-800 bg-slate-900 p-5 md:min-h-screen md:w-64 md:border-r md:border-b-0">
        <div className="mb-8 flex items-center gap-3">
          <div className="rounded-xl bg-emerald-500 p-2 text-slate-950">
            <Activity size={22} />
          </div>

          <div>
            <h1 className="font-bold">EPL Prediction</h1>
            <p className="text-xs text-slate-400">Admin Panel</p>
          </div>
        </div>

        <p className="mb-3 text-xs font-semibold uppercase tracking-wider text-slate-500">
          Administration
        </p>

        <nav className="flex gap-2 overflow-x-auto md:flex-col">
          <NavLink
            to="/admin/dataset"
            className={({ isActive }) =>
              `flex shrink-0 items-center gap-3 rounded-lg px-4 py-3 text-sm transition ${
                isActive
                  ? "bg-emerald-500 font-semibold text-slate-950"
                  : "text-slate-400 hover:bg-slate-800 hover:text-white"
              }`
            }
          >
            <Database size={19} />
            Dataset Management
          </NavLink>
        </nav>

        <div className="mt-8 border-t border-slate-800 pt-5">
          <button
            type="button"
            onClick={handleLogout}
            className="flex w-full items-center gap-3 rounded-lg px-4 py-3 text-sm text-slate-400 transition hover:bg-red-500/10 hover:text-red-400"
          >
            <LogOut size={19} />
            Logout
          </button>
        </div>
      </aside>

      <div className="min-w-0 flex-1">
        <header className="flex items-center justify-between border-b border-slate-800 px-6 py-5">
          <div>
            <p className="text-sm font-medium">Administration</p>
            <p className="text-xs text-slate-500">EPL Prediction System</p>
          </div>

          <div className="flex items-center gap-2 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3 py-1.5 text-xs text-emerald-400">
            <ShieldCheck size={14} />
            Administrator
          </div>
        </header>

        <main className="mx-auto max-w-7xl p-6 lg:p-8">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
