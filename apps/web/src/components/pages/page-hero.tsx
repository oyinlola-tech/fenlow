import { ButtonLink } from "../button-link";
import { Icon } from "../icon";

type PageHeroProps = {
  eyebrow: string;
  icon: string;
  title: string;
  subtitle: string;
  primary: { label: string; href: string };
  secondary: { label: string; href: string };
};

export function PageHero({ eyebrow, icon, title, subtitle, primary, secondary }: PageHeroProps) {
  return (
    <header className="page-hero">
      <span className="page-eyebrow">
        <Icon name={icon} size={14} />
        {eyebrow}
      </span>
      <h1 className="text-h1-60 page-title">{title}</h1>
      <p className="page-subtitle">{subtitle}</p>
      <div className="hero-actions">
        <ButtonLink href={primary.href}>{primary.label}</ButtonLink>
        <ButtonLink href={secondary.href} variant="secondary">
          {secondary.label}
        </ButtonLink>
      </div>
    </header>
  );
}
