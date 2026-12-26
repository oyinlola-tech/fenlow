type LogoProps = { className?: string; markOnly?: boolean; invert?: boolean };

export function LogoMark({
  size = 28,
  invert = false,
}: {
  size?: number;
  invert?: boolean;
}) {
  return (
    <svg
      className="fenlow-mark"
      width={size}
      height={size}
      viewBox="0 0 32 32"
      aria-hidden="true"
    >
      <path
        d="M4 10 12 3h17l-5 7H13l-2 2v15l-7 4V10Z"
        fill={invert ? "currentColor" : "var(--accent-500)"}
      />
      <path
        d="M14 15 17 12h10l-5 7h-5l-3 5v-9Z"
        fill={invert ? "currentColor" : "var(--accent-400)"}
      />
    </svg>
  );
}

export function Logo({
  className,
  markOnly = false,
  invert = false,
}: LogoProps) {
  return (
    <span className={`logo ${className ?? ""}`}>
      <LogoMark invert={invert} />
      {!markOnly && <span className="logo-word">fenlow</span>}
    </span>
  );
}
