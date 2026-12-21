"use client";

import Link from "next/link";
import { Logo } from "../logo";
import { ThemeSelect } from "../theme/theme-provider";
import { NotificationInbox } from "./notification-inbox";

export function WorkspaceHeader({
  current,
  onNotification,
  onSignOut,
}: {
  current?: { id: string };
  onNotification: (conversation: string) => void;
  onSignOut: () => Promise<void>;
}) {
  return (
    <header className="console-header">
      <Link href="/" aria-label="Fenlow home">
        <Logo />
      </Link>
      <div className="console-account">
        {current && (
          <NotificationInbox key={current.id} workspace={current.id} onOpen={onNotification} />
        )}
        <ThemeSelect />
        <Link className="console-button" href="/account-security">
          Account security
        </Link>
        <button className="console-button" onClick={() => void onSignOut()}>
          Sign out
        </button>
      </div>
    </header>
  );
}
