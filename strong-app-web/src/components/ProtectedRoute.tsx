import { Navigate, Outlet } from "react-router-dom";
import { useAuth } from "../app/AuthContext";

export function ProtectedRoute() {
  const { ready, user } = useAuth();
  if (!ready) return <div>Loading…</div>;
  return user ? <Outlet /> : <Navigate to="/login" replace />;
}
