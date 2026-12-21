import type { Feature } from "../../content/product-pages";
import { Icon } from "../icon";

export function FeatureGrid({ title, features }: { title: string; features: Feature[] }) {
  return (
    <section className="page-section shell">
      <h2 className="text-h2 page-section-title">{title}</h2>
      <ul className="feature-grid">
        {features.map((feature) => (
          <li key={feature.title}>
            <span className="tombstones-icon">
              <Icon name={feature.icon} size={20} />
            </span>
            <h3 className="feature-title">{feature.title}</h3>
            <p className="feature-body">{feature.body}</p>
          </li>
        ))}
      </ul>
    </section>
  );
}

export function StepList({
  title,
  steps,
  mono = false,
}: {
  title: string;
  steps: string[];
  mono?: boolean;
}) {
  return (
    <section className="page-band">
      <div className="shell">
        <h2 className="text-h2 page-section-title">{title}</h2>
        <ol className="step-list">
          {steps.map((step, index) => (
            <li key={step}>
              <span className="step-number">{String(index + 1).padStart(2, "0")}</span>
              <span className={mono ? "step-text is-mono" : "step-text"}>{step}</span>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}
