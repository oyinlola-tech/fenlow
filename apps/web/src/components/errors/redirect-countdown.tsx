"use client";

import { useEffect, useState } from "react";

export function RedirectCountdown({ target, seconds }: { target: string; seconds: number }) {
  const [left, setLeft] = useState(seconds);
  const [paused, setPaused] = useState(false);

  useEffect(() => {
    if (paused) return;
    if (left <= 0) {
      window.location.assign(target);
      return;
    }
    const timer = window.setTimeout(() => setLeft(left - 1), 1000);
    return () => window.clearTimeout(timer);
  }, [left, paused, target]);

  return (
    <div className="error-redirect">
      <a className="error-home" href={target} rel="noopener noreferrer">
        Continue now.
      </a>
      <p className="error-countdown" aria-live="polite">
        {paused ? (
          <button type="button" className="error-retry" onClick={() => setPaused(false)}>
            Resume redirect
          </button>
        ) : (
          <>
            Redirecting in <strong>{left}s</strong> ·{" "}
            <button type="button" className="error-retry" onClick={() => setPaused(true)}>
              Cancel
            </button>
          </>
        )}
      </p>
    </div>
  );
}
