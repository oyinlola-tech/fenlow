import Link from "next/link";
import { Icon } from "../icon";
import { Logo } from "../logo";
import { ThemeSelect } from "../theme/theme-provider";

const navigation = [
  { label: "Overview", href: "/console", icon: "layout" },
  { label: "Files", href: "/product/library", icon: "file" },
  { label: "Collections", href: "/product/library", icon: "layers" },
  { label: "Messages", href: "/solutions/studios", icon: "message" },
  { label: "Shared deliveries", href: "/product/delivery", icon: "download" },
  { label: "Upload requests", href: "/product/upload-requests", icon: "scan" },
  { label: "Members", href: "/solutions/studios", icon: "users" },
  { label: "Storage and billing", href: "/product/billing", icon: "receipt" },
];

const recentFiles = [
  { name: "Ceremony originals", detail: "80 photos · Collection", status: "Available" },
  { name: "Reception gallery", detail: "120 photos · Collection", status: "Available" },
  { name: "Wedding highlights.mov", detail: "2.4 GB · Video", status: "Processing" },
];

export function WorkspaceOverview() {
  return (
    <div className="console-shell">
      <header className="console-header">
        <Link href="/" aria-label="Fenlow home">
          <Logo />
        </Link>
        <div className="console-account">
          <span>Studio workspace</span>
          <Link href="/workspace" className="btn btn-primary btn-sm">
            Open workspace
          </Link>
          <ThemeSelect />
        </div>
      </header>
      <div className="console-layout">
        <nav className="console-sidebar" aria-label="Workspace preview">
          <p className="console-kicker">Workspace</p>
          {navigation.map((item, index) => (
            <Link
              key={item.label}
              className={`console-nav ${index === 0 ? "is-active" : ""}`}
              href={item.href}
            >
              <Icon name={item.icon} size={16} /> {item.label}
            </Link>
          ))}
          <p className="console-sidebar-note">Illustrative workspace preview</p>
        </nav>
        <main className="console-main">
          <header className="console-page-heading">
            <div>
              <p className="console-kicker">Larkspur Studio</p>
              <h1>Workspace overview</h1>
              <p className="console-muted">A look at your media, deliveries and storage.</p>
            </div>
            <Link href="/product/delivery" className="btn btn-primary btn-sm">
              Explore delivery
            </Link>
          </header>
          <div className="console-overview">
            <section className="console-stats" aria-label="Sample workspace statistics">
              <article>
                <span>Storage used</span>
                <strong>1.4 GB</strong>
                <small>Of 2 GB trial capacity</small>
              </article>
              <article>
                <span>Active deliveries</span>
                <strong>3</strong>
                <small>Private client links</small>
              </article>
              <article>
                <span>Workspace members</span>
                <strong>4</strong>
                <small>Of 5 trial seats</small>
              </article>
            </section>
            <section className="console-record-section">
              <div className="console-section-heading">
                <h2>Recent media</h2>
                <Link href="/product/library">Explore library</Link>
              </div>
              <div className="console-record-list">
                {recentFiles.map((file) => (
                  <div className="console-record" key={file.name}>
                    <div>
                      <strong>{file.name}</strong>
                      <p>{file.detail}</p>
                    </div>
                    <span
                      className={`console-status ${file.status === "Processing" ? "is-pending" : ""}`}
                    >
                      {file.status}
                    </span>
                  </div>
                ))}
              </div>
            </section>
            <section className="console-record-section">
              <div className="console-section-heading">
                <h2>Recent conversation</h2>
              </div>
              <div className="console-record">
                <div>
                  <strong>Wedding highlights</strong>
                  <p>“The original footage is ready for review.”</p>
                </div>
                <span>Today</span>
              </div>
            </section>
          </div>
        </main>
      </div>
    </div>
  );
}
