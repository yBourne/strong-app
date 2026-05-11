import { createContext, useContext, useEffect, useState } from "react";
import { api, setToken } from "../api/client";

interface AuthState {
  user: { id: string; email: string } | null;
  ready: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<AuthState["user"]>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    api.me().then(setUser).catch(() => setToken(null)).finally(() => setReady(true));
  }, []);

  const value: AuthState = {
    user,
    ready,
    async login(email, password) {
      const response = await api.login(email, password);
      setToken(response.token);
      setUser(response.user);
    },
    async register(email, password) {
      const response = await api.register(email, password);
      setToken(response.token);
      setUser(response.user);
    },
    logout() {
      setToken(null);
      setUser(null);
    },
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) throw new Error("useAuth must be used within AuthProvider");
  return context;
}
