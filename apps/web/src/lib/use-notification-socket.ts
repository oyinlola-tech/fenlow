"use client";

import { useEffect, useRef } from "react";

export function useNotificationSocket(workspace: string, onChange: () => void) {
  const callback = useRef(onChange);
  useEffect(() => { callback.current = onChange; }, [onChange]);

  useEffect(() => {
    let stopped = false;
    let socket: WebSocket | undefined;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let attempts = 0;

    function connect() {
      if (stopped) return;
      const url = new URL(process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080");
      url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
      url.pathname = "/v1/notifications/socket";
      socket = new WebSocket(url);
      socket.onmessage = (event) => {
        let frame: { type?: string; event?: { workspaceId?: string } };
        try { frame = JSON.parse(String(event.data)); } catch { return; }
        if (frame.type === "connected") {
          attempts = 0;
          callback.current();
        } else if (frame.type === "notification.created" && frame.event?.workspaceId === workspace) {
          callback.current();
        }
      };
      socket.onerror = () => socket?.close();
      socket.onclose = () => {
        if (stopped) return;
        const delay = Math.min(30000, 500 * 2 ** Math.min(attempts++, 6));
        timer = setTimeout(connect, delay * (0.5 + Math.random() / 2));
      };
    }

    connect();
    return () => {
      stopped = true;
      if (timer) clearTimeout(timer);
      socket?.close();
    };
  }, [workspace]);
}
