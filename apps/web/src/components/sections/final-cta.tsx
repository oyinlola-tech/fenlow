import { ButtonLink } from "../button-link";

export function FinalCta() {
  return (
    <section className="final-cta" aria-labelledby="final-cta-title">
      <h2 id="final-cta-title" className="text-h1 final-cta-title">
        Ready to share your originals?
      </h2>
      <p className="final-cta-body">Explore the workspace and bring your creative team together.</p>
      <div className="final-cta-actions">
        <ButtonLink href="/workspace">Open workspace</ButtonLink>
        <ButtonLink href="/console" variant="outline">
          Explore demo
        </ButtonLink>
      </div>
    </section>
  );
}
