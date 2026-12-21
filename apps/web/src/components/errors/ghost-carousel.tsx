import type { CSSProperties } from "react";
import { GHOST_CARDS } from "../../errors";
import { Icon } from "../icon";

const STEP = 360 / GHOST_CARDS.length;

export function GhostCarousel() {
  return (
    <div className="ghost-carousel" aria-hidden="true">
      <div className="ghost-ring">
        {GHOST_CARDS.map((card, index) => (
          <div
            key={card.label}
            className="ghost-card"
            style={{ "--angle": `${index * STEP}deg`, "--tone": card.tone } as CSSProperties}
          >
            <span className="ghost-card-art">
              <span className="ghost-card-icon">
                <Icon name={card.icon} size={22} />
              </span>
              <span className="ghost-card-lines">
                <span />
                <span />
                <span />
              </span>
            </span>
            <span className="ghost-card-label">{card.label}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
