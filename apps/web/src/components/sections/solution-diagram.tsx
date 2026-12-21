import { SOLUTION_CARDS } from "../../content/demo";
import { Icon } from "../icon";
import { LogoMark } from "../logo";

export function SolutionDiagram() {
  return (
    <div className="diagram solution-diagram" aria-label="Fenlow media delivery workflow">
      <span className="solution-root">
        <LogoMark size={18} />
        Delivery DLV-0142
      </span>
      <svg
        className="diagram-lines solution-lines"
        viewBox="0 0 1000 80"
        preserveAspectRatio="none"
        aria-hidden="true"
      >
        <path
          d="M 500 0 L 500 20 M 125 80 L 125 40 Q 125 20 145 20 L 855 20 Q 875 20 875 40 L 875 80 M 375 80 L 375 20 M 625 80 L 625 20"
          vectorEffect="non-scaling-stroke"
        />
      </svg>
      <ol className="solution-cards">
        {SOLUTION_CARDS.map((card) => (
          <li key={card.text}>
            <div className="solution-card">
              <span className="solution-check">
                <Icon name="check" size={14} />
              </span>
              <span>
                <span className="solution-meta">Complete</span>
                <span className="solution-text">{card.text}</span>
              </span>
            </div>
            <span className="solution-cursor" data-tone={card.tone}>
              {card.actor === "fenlow" ? <LogoMark size={12} invert /> : null}
              {card.actor}
            </span>
          </li>
        ))}
      </ol>
    </div>
  );
}
