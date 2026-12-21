"use client";

import { useState } from "react";
import Link from "next/link";
import { DEMO_MEDIA } from "../../content/demo-media";
import { Icon } from "../icon";
import { LogoMark } from "../logo";
import { MediaIllustration } from "./media-illustration";

const views = ["Library", "Delivery", "Activity"] as const;
type View = (typeof views)[number];
const events = [
  { title: "Delivery opened", detail: "Guest session · Web browser", time: "10:42" },
  { title: "Download authorized", detail: "Reception_001.RAW", time: "10:44" },
  { title: "Delivery created", detail: "Larkspur Studio · 3 files", time: "10:38" },
];

export function InteractiveDemo() {
  const [view, setView] = useState<View>("Library");
  const [selected, setSelected] = useState<number | null>(null);
  const [filter, setFilter] = useState("All");
  const [eventIndex, setEventIndex] = useState<number | null>(null);

  function changeView(next: View) {
    setView(next);
    setSelected(null);
    setEventIndex(null);
  }

  return (
    <section className="interactive-demo" aria-label="Interactive sample workspace">
      <div className="demo-topbar">
        <div className="demo-brand">
          <LogoMark size={28} />
          <span>
            <strong>Larkspur Studio</strong>
            <small>Sample workspace</small>
          </span>
        </div>
        <span className="demo-indicator">
          <span /> Interactive demo
        </span>
      </div>
      <div className="demo-layout">
        <nav className="demo-nav" aria-label="Demo views">
          {views.map((item, index) => (
            <button
              key={item}
              type="button"
              aria-pressed={view === item}
              onClick={() => changeView(item)}
            >
              <Icon name={["images", "download", "scroll"][index]} size={18} />
              {item}
            </button>
          ))}
          <Link href="/workspace" className="demo-workspace-link">
            Open workspace <Icon name="arrow-up-right" size={15} />
          </Link>
        </nav>
        <div className="demo-content">
          {view === "Library" && (
            <>
              <div className="demo-heading">
                <div>
                  <p className="demo-eyebrow">Media library</p>
                  <h2>Studio originals</h2>
                </div>
                <span className="demo-count">3 files</span>
              </div>
              <div className="demo-filters" aria-label="Filter sample media">
                {["All", "Photo", "Video"].map((item) => (
                  <button
                    key={item}
                    type="button"
                    aria-pressed={filter === item}
                    onClick={() => {
                      setFilter(item);
                      setSelected(null);
                    }}
                  >
                    {item === "Photo" ? "Photos" : item === "Video" ? "Videos" : item}
                  </button>
                ))}
              </div>
              <div className="demo-grid">
                {DEMO_MEDIA.map(
                  (media, index) =>
                    (filter === "All" || media.type === filter) && (
                      <button
                        className="demo-card"
                        key={media.file}
                        type="button"
                        onClick={() => setSelected(index)}
                      >
                        <MediaIllustration variant={index} />
                        <span>
                          <strong>{media.name}</strong>
                          <small>{media.type} · Original</small>
                        </span>
                      </button>
                    ),
                )}
              </div>
            </>
          )}
          {view === "Delivery" && (
            <>
              <p className="demo-eyebrow">Client delivery</p>
              <h2>Studio collection</h2>
              <p className="demo-description">A private gallery with original downloads enabled.</p>
              <div className="demo-grid">
                {DEMO_MEDIA.map((media, index) => (
                  <button
                    className="demo-card"
                    key={media.file}
                    type="button"
                    onClick={() => setSelected(index)}
                  >
                    <MediaIllustration variant={index} />
                    <span>
                      <strong>{media.name}</strong>
                      <small>Preview file</small>
                    </span>
                  </button>
                ))}
              </div>
            </>
          )}
          {view === "Activity" && (
            <>
              <p className="demo-eyebrow">Access history</p>
              <h2>Delivery activity</h2>
              <div className="demo-events">
                {events.map((event, index) => (
                  <button
                    key={event.title}
                    type="button"
                    onClick={() => setEventIndex(eventIndex === index ? null : index)}
                    aria-expanded={eventIndex === index}
                  >
                    <span>
                      <strong>{event.title}</strong>
                      <small>{event.detail}</small>
                    </span>
                    <time>{event.time} UTC</time>
                  </button>
                ))}
              </div>
              {eventIndex !== null && (
                <p className="demo-detail">
                  Sample event · {events[eventIndex].title} · {events[eventIndex].time} UTC
                </p>
              )}
            </>
          )}
          {selected !== null && (
            <div className="demo-selected" role="region" aria-label="Sample file details">
              <MediaIllustration variant={selected} />
              <div>
                <strong>{DEMO_MEDIA[selected].name}</strong>
                <small>{DEMO_MEDIA[selected].file}</small>
              </div>
              <button
                type="button"
                onClick={() => setSelected(null)}
                aria-label="Close file details"
              >
                <Icon name="close" size={18} />
              </button>
            </div>
          )}
        </div>
      </div>
    </section>
  );
}
