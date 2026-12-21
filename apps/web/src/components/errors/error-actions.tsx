import Link from "next/link";
import { LINKS } from "../../content/site";

export function HomeLink({ label = "Take me home." }: { label?: string }) {
  return (
    <Link href={LINKS.home} className="error-home">
      {label}
    </Link>
  );
}

export function SecondaryLinks() {
  return (
    <p className="error-secondary">
      <Link href={LINKS.docs}>Read the docs</Link>
      <span aria-hidden="true">·</span>
      <Link href={LINKS.availability}>Service availability</Link>
    </p>
  );
}
