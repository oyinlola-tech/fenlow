import { DEMO_LABEL } from "../../content/demo";
import type { ProductTab } from "../../content/products";
import { Icon } from "../icon";

const TONE_ICON: Record<string, string> = {
  ok: "check",
  warn: "refresh",
  err: "alert",
  muted: "file",
  accent: "scan",
};
const DEVICE: Record<string, string> = {
  library: "window",
  delivery: "terminal",
  sharing: "phone",
  billing: "document",
};

function Rows({ tab }: { tab: ProductTab }) {
  return (
    <ul className="mock-rows">
      {tab.rows.map((row) => (
        <li key={row.label} data-tone={row.tone}>
          <span className="mock-row-icon">
            <Icon name={TONE_ICON[row.tone]} size={13} />
          </span>
          <span className="mock-row-label">{row.label}</span>
          {row.meta ? <span className="mock-row-meta">{row.meta}</span> : null}
        </li>
      ))}
    </ul>
  );
}

export function ProductMock({ productId, tab }: { productId: string; tab: ProductTab }) {
  const device = DEVICE[productId] ?? "window";
  return (
    <div className={`mock mock-${device}`} key={tab.label}>
      {device === "phone" ? <div className="mock-island" /> : null}
      {device === "window" || device === "terminal" ? (
        <div className="mock-chrome">
          <span className="tl tl-r" />
          <span className="tl tl-y" />
          <span className="tl tl-g" />
        </div>
      ) : null}
      <div className="mock-body">
        <p className="mock-heading">
          {device === "terminal" ? <span className="term-prompt">$ </span> : null}
          {tab.heading}
        </p>
        <Rows tab={tab} />
        <span className="mock-tag">{DEMO_LABEL}</span>
      </div>
    </div>
  );
}
