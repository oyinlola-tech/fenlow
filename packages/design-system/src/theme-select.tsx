import type { ChangeEvent } from "react";

export type ThemePreference = "light" | "dark" | "system";

export function ThemeSelect({
  value,
  onChange,
}: {
  value: ThemePreference;
  onChange: (value: ThemePreference) => void;
}) {
  function selectTheme(event: ChangeEvent<HTMLSelectElement>) {
    onChange(event.target.value as ThemePreference);
  }

  return (
    <label className="theme-select">
      Theme
      <select value={value} onChange={selectTheme}>
        <option value="system">System</option>
        <option value="light">Light</option>
        <option value="dark">Dark</option>
      </select>
    </label>
  );
}
