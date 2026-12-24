import { BrowserRouter, Route, Routes } from "react-router";

import MainLayout from "./layouts/MainLayout";
import AdminLayout from "./layouts/AdminLayout";

import DashboardPage from "./pages/DashboardPage";
import PredictionsPage from "./pages/PredictionsPage";
import MatchHistoryPage from "./pages/MatchHistoryPage";
import ModelEvaluationPage from "./pages/ModelEvaluationPage";
import AdminLoginPage from "./pages/AdminLoginPage";
import AdminDatasetPage from "./pages/AdminDatasetPage";

import ProtectedRoute from "./components/ProtectedRoute";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        {/* Public Routes */}
        <Route element={<MainLayout />}>
          <Route index element={<DashboardPage />} />
          <Route path="predictions" element={<PredictionsPage />} />
          <Route path="matches" element={<MatchHistoryPage />} />
          <Route path="evaluation" element={<ModelEvaluationPage />} />
        </Route>

        {/* Admin Login */}
        <Route path="admin/login" element={<AdminLoginPage />} />

        {/* Protected Admin Routes */}
        <Route element={<ProtectedRoute />}>
          <Route path="admin" element={<AdminLayout />}>
            <Route path="dataset" element={<AdminDatasetPage />} />
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;
