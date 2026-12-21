import { useEffect, useState } from "react";
import { Logo, ThemeSelect, type ThemePreference } from "@fenlow/design-system";
import { StaffAuth } from "../features/auth/staff-auth";
import { OperationsWorkspace } from "../features/operations/operations-workspace";
import { createStaffApi } from "../shared/api";
import type { StaffSession } from "../shared/session";
import { applyTheme, readTheme, saveTheme } from "./theme";

export function AdminApp() {
  const [theme, setTheme] = useState<ThemePreference>(readTheme);
  const [session, setSession] = useState<StaffSession | null>(null);

  useEffect(() => {
    applyTheme(theme);
    const media = matchMedia("(prefers-color-scheme: dark)");
    const change = () => applyTheme(theme);
    media.addEventListener("change", change);
    return () => media.removeEventListener("change", change);
  }, [theme]);

  useEffect(() => {
    const expire = () => setSession(null);
    window.addEventListener("fenlow-staff-expired", expire);
    return () => window.removeEventListener("fenlow-staff-expired", expire);
  }, []);

  async function signOut() {
    if (session) {
      try {
        await createStaffApi(session.token).staffLogout();
      } catch {}
    }
    setSession(null);
  }

  return (
    <div className="admin-app">
      <header className="admin-header">
        <div className="admin-brand">
          <Logo />
          <span>Admin</span>
        </div>
        <div className="header-actions">
          <ThemeSelect
            value={theme}
            onChange={(value) => {
              setTheme(value);
              saveTheme(value);
            }}
          />
          {session && (
            <button className="secondary" onClick={signOut}>
              Sign out
            </button>
          )}
        </div>
      </header>
      {session ? (
        <OperationsWorkspace session={session} />
      ) : (
        <StaffAuth onSession={setSession} />
      )}
    </div>
  );
}
