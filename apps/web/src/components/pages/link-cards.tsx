import { SmartLink } from "../button-link";
import { Icon } from "../icon";

export type LinkCard = { href: string; icon: string; eyebrow: string; title: string; body: string };

export function LinkCards({ cards, title }: { cards: LinkCard[]; title?: string }) {
  return (
    <section className="page-section shell">
      {title ? <h2 className="text-h2 page-section-title">{title}</h2> : null}
      <ul className="link-cards">
        {cards.map((card) => (
          <li key={card.href + card.title}>
            <SmartLink href={card.href} className="link-card">
              <span className="link-card-top">
                <span className="tombstones-icon">
                  <Icon name={card.icon} size={20} />
                </span>
                <Icon name="arrow-up-right" size={18} />
              </span>
              <span className="link-card-eyebrow">{card.eyebrow}</span>
              <span className="link-card-title">{card.title}</span>
              <span className="link-card-body">{card.body}</span>
            </SmartLink>
          </li>
        ))}
      </ul>
    </section>
  );
}
