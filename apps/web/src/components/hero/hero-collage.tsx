"use client";

import { useEffect, useState, type CSSProperties, type KeyboardEvent } from "react";
import { DEMO_LABEL } from "../../content/demo";
import { MediaWorkspacePreview } from "./media-workspace-preview";
import { FeedWindow } from "./feed-window";
import { MenuBar } from "./menu-bar";
import { PhoneWindow } from "./phone-window";
import { TransferQueuePreview } from "./transfer-queue-preview";

type Frame = { id: string; label: string; x: number; y: number; w: number; h: number; z: number };

const STAGE = { w: 1696, h: 1024 };
const FRAMES: Frame[] = [
  { id: "dashboard", label: "Fenlow dashboard", x: 244, y: 94, w: 1208, h: 812, z: 1 },
  { id: "feed", label: "Delivery activity", x: 560, y: 470, w: 560, h: 440, z: 3 },
  { id: "terminal", label: "Fenlow upload transfers", x: 1150, y: 300, w: 420, h: 480, z: 4 },
  { id: "phone", label: "Fenlow mobile", x: 110, y: 200, w: 290, h: 610, z: 5 },
];

const CONTENT: Record<string, React.ReactNode> = {
  dashboard: <MediaWorkspacePreview />,
  feed: <FeedWindow />,
  terminal: <TransferQueuePreview />,
  phone: <PhoneWindow />,
};

function zoomStyle(frame: Frame, focused: boolean): CSSProperties {
  const base: CSSProperties = {
    left: `calc(var(--u) * ${frame.x})`,
    top: `calc(var(--u) * ${frame.y})`,
    width: `calc(var(--u) * ${frame.w})`,
    height: `calc(var(--u) * ${frame.h})`,
    zIndex: focused ? 20 : frame.z,
  };
  if (!focused) return base;
  const scale = Math.min(1.45, (STAGE.w * 0.86) / frame.w, (STAGE.h * 0.88) / frame.h);
  const dx = STAGE.w / 2 - (frame.x + frame.w / 2);
  const dy = STAGE.h / 2 - (frame.y + frame.h / 2);
  return {
    ...base,
    transform: `translate(calc(var(--u) * ${dx}), calc(var(--u) * ${dy})) scale(${scale})`,
  };
}

export function HeroCollage() {
  const [focus, setFocus] = useState<string | null>(null);

  useEffect(() => {
    const onKey = (event: globalThis.KeyboardEvent) => event.key === "Escape" && setFocus(null);
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, []);

  const toggle = (id: string) => setFocus((current) => (current === id ? null : id));
  const onKey = (event: KeyboardEvent, id: string) => {
    if (event.key !== "Enter" && event.key !== " ") return;
    event.preventDefault();
    toggle(id);
  };

  return (
    <div className="collage-container">
      <figure
        className="collage-scale"
        aria-label={`${DEMO_LABEL}: Fenlow across dashboard, delivery and mobile`}
      >
        <div className="collage-stage" data-focused={focus !== null}>
          <div className="collage-glow" aria-hidden="true" />
          <MenuBar />
          {FRAMES.map((frame) => (
            <div
              key={frame.id}
              role="button"
              tabIndex={0}
              aria-pressed={focus === frame.id}
              aria-label={`${focus === frame.id ? "Zoom out of" : "Zoom into"} ${frame.label}`}
              className="collage-frame"
              data-focused={focus === frame.id}
              style={zoomStyle(frame, focus === frame.id)}
              onClick={() => toggle(frame.id)}
              onKeyDown={(event) => onKey(event, frame.id)}
            >
              {CONTENT[frame.id]}
            </div>
          ))}
          <div className="collage-dim" aria-hidden="true" onClick={() => setFocus(null)} />
          <span className="collage-badge">{DEMO_LABEL}</span>
        </div>
      </figure>
    </div>
  );
}
