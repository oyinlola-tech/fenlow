import { HERO } from "../../content/sections";
import { ButtonLink } from "../button-link";
import { HeroCollage } from "./hero-collage";
import { HeroParticles } from "./hero-particles";
import { MobileWorkspacePreview } from "./mobile-workspace-preview";

export function HeroSection() {
  return (
    <section className="hero" id="top">
      <HeroParticles />
      <div className="hero-copy">
        <h1 className="text-h1 hero-title">
          {HERO.title[0]}
          <br />
          {HERO.title[1]}
        </h1>
        <p className="hero-subtitle">{HERO.subtitle}</p>
        <div className="hero-actions" id="hero-actions">
          <ButtonLink href="#how-it-works" id="homepage-hero-primary">
            See how it works
          </ButtonLink>
          <ButtonLink href="/console" variant="secondary" id="homepage-hero-secondary">
            Explore the demo
          </ButtonLink>
        </div>
      </div>
      <div className="hero-collage-wrap">
        <HeroCollage />
      </div>
      <div className="hero-mobile">
        <div className="hero-mobile-stage">
          <MobileWorkspacePreview />
        </div>
      </div>
    </section>
  );
}
