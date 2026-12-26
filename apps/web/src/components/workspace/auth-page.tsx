import Link from "next/link";
import { Logo } from "../logo";
import { ThemeToggle } from "../theme/theme-provider";

export function AuthHeader() {
  return (
    <header className="auth-header">
      <Link href="/" aria-label="Fenlow home">
        <Logo />
      </Link>
      <ThemeToggle />
    </header>
  );
}

export function AuthPage({ children }: { children: React.ReactNode }) {
  return (
    <div className="auth-page">
      <AuthHeader />
      {children}
    </div>
  );
}
