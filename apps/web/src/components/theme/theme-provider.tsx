"use client";

import { Moon, Sun } from "lucide-react";
import { createContext, useContext, useEffect, useSyncExternalStore } from "react";
import { ThemeSelect as SharedThemeSelect, type ThemePreference } from "@fenlow/design-system";

type Theme = ThemePreference;

const ThemeContext = createContext<{ theme: Theme; setTheme: (theme: Theme) => void }>({
  theme: "system",
  setTheme: () => {},
});

function readTheme(): Theme {
  try {
    const saved = localStorage.getItem("fenlow-theme");
    return saved === "light" || saved === "dark" ? saved : "system";
  } catch {
    return "system";
  }
}

function subscribeToTheme(listener: () => void) {
  window.addEventListener("storage", listener);
  window.addEventListener("fenlow-theme-change", listener);
  return () => {
    window.removeEventListener("storage", listener);
    window.removeEventListener("fenlow-theme-change", listener);
  };
}

function applyTheme(theme: Theme) {
  const dark =
    theme === "dark" ||
    (theme === "system" && window.matchMedia("(prefers-color-scheme: dark)").matches);
  document.documentElement.dataset.theme = dark ? "dark" : "light";
}

function saveTheme(theme: Theme) {
  try {
    localStorage.setItem("fenlow-theme", theme);
  } catch {
    applyTheme(theme);
    return;
  }
  window.dispatchEvent(new Event("fenlow-theme-change"));
}

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const theme = useSyncExternalStore(subscribeToTheme, readTheme, () => "system" as Theme);

  useEffect(() => {
    applyTheme(theme);
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const change = () => applyTheme(theme);
    media.addEventListener("change", change);
    return () => media.removeEventListener("change", change);
  }, [theme]);

  return (
    <ThemeContext.Provider value={{ theme, setTheme: saveTheme }}>{children}</ThemeContext.Provider>
  );
}

export function useThemePreference() {
  return useContext(ThemeContext).theme;
}

export function ThemeSelect() {
  const { theme, setTheme } = useContext(ThemeContext);
  return <SharedThemeSelect value={theme} onChange={setTheme} />;
}

export function ThemeToggle() {
  const { setTheme } = useContext(ThemeContext);
  return (
    <button
      type="button"
      className="theme-toggle"
      aria-label="Toggle light and dark mode"
      title="Toggle light and dark mode"
      onClick={() => setTheme(document.documentElement.dataset.theme === "dark" ? "light" : "dark")}
    >
      <Sun className="theme-sun" size={18} aria-hidden="true" />
      <Moon className="theme-moon" size={18} aria-hidden="true" />
    </button>
  );
}
