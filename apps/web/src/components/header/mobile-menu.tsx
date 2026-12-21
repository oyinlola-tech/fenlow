"use client";

import { useEffect, useState } from "react";
import { HEADER_ACTIONS, NAVIGATION } from "../../content/site";
import { ButtonLink, SmartLink } from "../button-link";
import { Icon } from "../icon";
import { Logo } from "../logo";

type MobileMenuProps = { open: boolean; onClose: () => void };

export function MobileMenu({ open, onClose }: MobileMenuProps) {
  const [panel, setPanel] = useState<string | null>(null);
  const active = NAVIGATION.find((entry) => entry.label === panel);

  useEffect(() => {
    if (!open) return;
    const onKey = (event: KeyboardEvent) => event.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = "";
    };
  }, [open, onClose]);

  const close = () => {
    setPanel(null);
    onClose();
  };

  return (
    <div
      id="mobile-menu"
      className="mobile-menu"
      data-open={open}
      aria-hidden={!open}
      inert={!open}
    >
      <div className="mobile-menu-top shell">
        <Logo />
        <button type="button" className="menu-button is-mobile" onClick={close}>
          <span className="sr-only">Close main menu</span>
          <Icon name="close" size={24} />
        </button>
      </div>
      <nav aria-label="Mobile navigation" className="mobile-menu-body">
        <div className="mobile-panel" data-active={panel === null}>
          <ul className="mobile-list">
            {NAVIGATION.map((entry) => (
              <li key={entry.label}>
                {entry.groups ? (
                  <button
                    type="button"
                    className="mobile-row"
                    onClick={() => setPanel(entry.label)}
                  >
                    <span className="mobile-icon">
                      <Icon name={entry.icon} size={20} />
                    </span>
                    <span className="mobile-label">{entry.label}</span>
                    <Icon name="chevron-right" size={18} />
                  </button>
                ) : (
                  <SmartLink href={entry.href ?? "#"} className="mobile-row" onClick={close}>
                    <span className="mobile-icon">
                      <Icon name={entry.icon} size={20} />
                    </span>
                    <span className="mobile-label">{entry.label}</span>
                    <Icon name="chevron-right" size={18} />
                  </SmartLink>
                )}
              </li>
            ))}
          </ul>
          <div className="mobile-actions">
            <ButtonLink href={HEADER_ACTIONS.primary.href} size="sm">
              {HEADER_ACTIONS.primary.label}
            </ButtonLink>
            <ButtonLink href={HEADER_ACTIONS.secondary.href} size="sm" variant="secondary">
              {HEADER_ACTIONS.secondary.label}
            </ButtonLink>
          </div>
        </div>
        <div className="mobile-panel is-sub" data-active={panel !== null}>
          <button type="button" className="mobile-back" onClick={() => setPanel(null)}>
            <Icon name="chevron-right" size={18} className="flip" />
            {active?.label}
          </button>
          {active?.groups?.map((group) => (
            <div key={group.label} className="mobile-group">
              <p className="mega-group-label">{group.label}</p>
              <ul className="mobile-list">
                {group.items.map((item) => (
                  <li key={item.label}>
                    <SmartLink href={item.href} className="mobile-row is-sub" onClick={close}>
                      <span className="mobile-icon">
                        <Icon name={item.icon ?? "sparkles"} size={18} />
                      </span>
                      <span className="mobile-label">{item.label}</span>
                    </SmartLink>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      </nav>
    </div>
  );
}
