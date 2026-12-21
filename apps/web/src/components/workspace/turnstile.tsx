"use client";

import Script from "next/script";
import { useEffect, useRef, useState } from "react";
import { useThemePreference } from "../theme/theme-provider";

type TurnstileAPI = {
  render: (
    element: HTMLElement,
    options: {
      sitekey: string;
      action: string;
      theme: "auto" | "light" | "dark";
      size: "flexible";
      callback: (token: string) => void;
      "expired-callback": () => void;
      "error-callback": () => void;
    },
  ) => string;
  remove: (id: string) => void;
};

declare global {
  interface Window {
    turnstile?: TurnstileAPI;
  }
}

export function SignupChallenge({
  onToken,
  reset,
  action,
}: {
  onToken: (token: string) => void;
  reset: number;
  action:
    | "web_signup"
    | "web_login"
    | "web_password_recovery"
    | "web_email_verification"
    | "web_resend_verification";
}) {
  const theme = useThemePreference();
  const element = useRef<HTMLDivElement>(null);
  const [ready, setReady] = useState(false);
  const [failed, setFailed] = useState(false);
  const sitekey = process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY;

  useEffect(() => {
    if (!ready || !sitekey || !element.current || !window.turnstile) return;
    const api = window.turnstile;
    onToken("");
    const id = api.render(element.current, {
      sitekey,
      action,
      theme: theme === "system" ? "auto" : theme,
      size: "flexible",
      callback: (token) => {
        setFailed(false);
        onToken(token);
      },
      "expired-callback": () => onToken(""),
      "error-callback": () => {
        setFailed(true);
        onToken("");
      },
    });
    return () => {
      api.remove(id);
    };
  }, [ready, sitekey, onToken, reset, action, theme]);

  if (!sitekey) return <p role="alert">Security verification is not configured.</p>;
  return (
    <>
      <Script
        src="https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit"
        strategy="afterInteractive"
        onReady={() => setReady(true)}
        onError={() => setFailed(true)}
      />
      <div ref={element} />
      {failed && <p role="alert">Verification could not load. Please refresh and try again.</p>}
    </>
  );
}
