import { PROBLEM_CARDS } from "../../content/demo";
import { Icon } from "../icon";

const PATHS = [
  "M 100 120 L 100 230 Q 100 250 120 250 L 330 250 Q 350 250 350 230 L 350 70 Q 350 50 370 50 L 560 50 Q 580 50 580 70 L 580 130",
  "M 150 210 L 150 110 Q 150 90 170 90 L 260 90 Q 280 90 280 110 L 280 160 Q 280 180 300 180 L 520 180",
  "M 420 60 L 420 180 Q 420 200 440 200 L 600 200 Q 620 200 620 220 L 620 270",
  "M 520 180 L 520 120 Q 520 100 540 100 L 760 100 Q 780 100 780 120 L 780 200",
  "M 640 160 L 840 160 Q 860 160 860 140 L 860 90",
  "M 620 270 L 620 290 Q 620 300 630 300 L 760 300 Q 780 300 780 280 L 780 200",
  "M 240 140 L 240 200 Q 240 220 220 220 L 140 220",
];

export function ProblemDiagram() {
  return (
    <div className="diagram problem-diagram" aria-label="Challenges in media delivery">
      <svg
        className="diagram-lines"
        viewBox="0 0 1000 320"
        preserveAspectRatio="none"
        aria-hidden="true"
      >
        {PATHS.map((d) => (
          <path key={d} d={d} vectorEffect="non-scaling-stroke" />
        ))}
      </svg>
      {PROBLEM_CARDS.map((card) => (
        <div
          key={card.meta}
          className="diagram-card"
          style={{ left: `${card.x}%`, top: `${card.y}%` }}
        >
          <span className="diagram-card-icon">
            <Icon name={card.icon} size={16} />
          </span>
          <span>
            <span className="diagram-card-meta">{card.meta}</span>
            <span className="diagram-card-text">{card.text}</span>
          </span>
        </div>
      ))}
      <span className="diagram-alert">
        <Icon name="alert" size={14} />
        Delivery delayed
      </span>
      <span className="diagram-spark" style={{ left: "8%", top: "26%" }} />
      <span className="diagram-spark" style={{ left: "55%", top: "4%" }} />
      <span className="diagram-spark" style={{ left: "76%", top: "70%" }} />
    </div>
  );
}
