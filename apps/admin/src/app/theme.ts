import type { ThemePreference } from "@fenlow/design-system";

const key = "fenlow-admin-theme";

export function readTheme(): ThemePreference {
  try {
    const value = localStorage.getItem(key);
    return value === "light" || value === "dark" ? value : "system";
  } catch {
    return "system";
  }
}

export function applyTheme(theme: ThemePreference) {
  const dark =
    theme === "dark" ||
    (theme === "system" && matchMedia("(prefers-color-scheme: dark)").matches);
  document.documentElement.dataset.theme = dark ? "dark" : "light";
}

export function saveTheme(theme: ThemePreference) {
  try {
    localStorage.setItem(key, theme);
  } catch {
    return;
  }
}
