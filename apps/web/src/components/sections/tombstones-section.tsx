import { TOMBSTONES } from "../../content/sections";
import { ButtonLink } from "../button-link";
import { Icon } from "../icon";
import { NetworkCanvas } from "./network-canvas";

export function TombstonesSection() {
  return (
    <section id="tombstones" className="tombstones">
      <NetworkCanvas />
      <div className="tombstones-inner">
        <header className="tombstones-header">
          <span className="tombstones-mark">
            <Icon name="fingerprint" size={44} strokeWidth={1.75} />
          </span>
          <h2 className="text-h2">{TOMBSTONES.title}</h2>
          <p className="text-body">{TOMBSTONES.body}</p>
          <ButtonLink
            href={TOMBSTONES.link.href}
            variant="invert-outline"
            size="md"
            className="tombstones-link"
          >
            {TOMBSTONES.link.label}
          </ButtonLink>
        </header>
        <ul className="tombstones-cards">
          {TOMBSTONES.cards.map((card) => (
            <li key={card.text}>
              <span className="tombstones-icon">
                <Icon name={card.icon} size={20} />
              </span>
              <p>{card.text}</p>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}
