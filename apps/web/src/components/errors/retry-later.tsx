"use client";

import { useEffect, useState } from "react";

export function RetryLater({ seconds }: { seconds: number }) {
  const [left, setLeft] = useState(seconds);

  useEffect(() => {
    if (left <= 0) return;
    const timer = window.setTimeout(() => setLeft(left - 1), 1000);
    return () => window.clearTimeout(timer);
  }, [left]);

  return (
    <p className="error-countdown" aria-live="polite">
      {left > 0 ? (
        <>
          You can try again in <strong>{left}s</strong>
        </>
      ) : (
        <button type="button" className="error-retry" onClick={() => window.history.back()}>
          Try again now
        </button>
      )}
    </p>
  );
}
