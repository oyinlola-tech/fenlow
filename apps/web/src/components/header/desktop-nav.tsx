"use client";

import { useEffect, useRef, useState } from "react";
import Image from "next/image";
import { LINKS } from "../../content/site";
import { DEMO_MEDIA } from "../../content/demo-media";
import { SmartLink } from "../button-link";
import { Icon } from "../icon";

const destinations = [
  { label: "Product", href: LINKS.products, image: 0 },
  { label: "Media library", href: LINKS.lineagePage, image: 1 },
  { label: "Client delivery", href: LINKS.deletionPage, image: 0 },
  { label: "Solutions", href: LINKS.solutions, image: 2 },
  { label: "Resources", href: LINKS.howItWorks, image: 1 },
];

export function DesktopNav() {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setOpen(false);
        trigger.current?.focus();
      }
    };
    const onPointer = (event: PointerEvent) => {
      if (!root.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", onPointer);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", onPointer);
    };
  }, [open]);

  return (
    <nav
      className="gallery-nav"
      aria-label="Main navigation"
      ref={root}
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false);
      }}
    >
      <button
        ref={trigger}
        className="gallery-nav-trigger"
        type="button"
        aria-expanded={open}
        aria-controls="gallery-nav-panel"
        onClick={() => setOpen(!open)}
      >
        <Icon name={open ? "close" : "menu"} size={19} />
        <span>{open ? "Close" : "Menu"}</span>
      </button>
      {open && (
        <div className="gallery-nav-panel" id="gallery-nav-panel">
          <p className="gallery-nav-label">Explore Fenlow</p>
          <ul>
            {destinations.map((item, index) => (
              <li key={item.href}>
                <SmartLink
                  href={item.href}
                  className="gallery-nav-link"
                  onClick={() => setOpen(false)}
                >
                  <span className="gallery-nav-number">{String(index + 1).padStart(2, "0")}</span>
                  <span>{item.label}</span>
                  <Image
                    src={DEMO_MEDIA[item.image].image.replace(".png", "-nav.webp")}
                    alt=""
                    width={64}
                    height={42}
                    unoptimized
                    loading="eager"
                  />
                </SmartLink>
              </li>
            ))}
          </ul>
          <SmartLink href="/workspace" className="gallery-nav-cta" onClick={() => setOpen(false)}>
            Open workspace <Icon name="arrow" size={18} />
          </SmartLink>
        </div>
      )}
    </nav>
  );
}
