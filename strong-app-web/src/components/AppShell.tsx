import { Link, Outlet } from "react-router-dom";
import { useAuth } from "../app/AuthContext";
import "../styles/app.css";

export function AppShell() {
  const { logout, user } = useAuth();
  return (
    <div className="shell">
      <aside className="sidebar">
        <div>
          <p className="eyebrow">Strong App</p>
          <h1>Train with history, not guesswork.</h1>
        </div>
        <nav>
          <Link to="/">Dashboard</Link>
          <Link to="/templates">Templates</Link>
          <Link to="/exercises">Exercises</Link>
          <Link to="/workout/active">Active Workout</Link>
          <Link to="/history">History</Link>
        </nav>
        <div className="sidebar-footer">
          <span>{user?.email}</span>
          <button onClick={logout}>Log out</button>
        </div>
      </aside>
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}
