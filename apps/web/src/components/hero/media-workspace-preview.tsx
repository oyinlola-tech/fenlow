import { Icon } from "../icon";
import { LogoMark } from "../logo";
import { MediaIllustration } from "./media-illustration";

const navigation = [
  { label: "Overview", icon: "layout" },
  { label: "Media", icon: "file" },
  { label: "Collections", icon: "layers" },
  { label: "Messages", icon: "message" },
  { label: "Client deliveries", icon: "download" },
] as const;

const media = ["Ceremony originals", "Reception gallery", "Venue details"];

export function MediaWorkspacePreview({ standalone = false }: { standalone?: boolean }) {
  return (
    <div className={`win win-light media-preview ${standalone ? "is-standalone" : ""}`}>
      <div className="win-chrome">
        <span className="tl tl-r" />
        <span className="tl tl-y" />
        <span className="tl tl-g" />
      </div>
      <div className="win-body media-preview-body">
        <nav className="media-preview-nav">
          <div className="dash-workspace">
            <LogoMark />
            <span>
              <strong>Larkspur Studio</strong>
              <small>Workspace</small>
            </span>
          </div>
          {navigation.map((item) => (
            <span key={item.label} data-active={item.label === "Media"}>
              <Icon name={item.icon} />
              {item.label}
            </span>
          ))}
        </nav>
        <div className="media-preview-main">
          <div className="media-preview-toolbar">
            <span>Workspace / Media</span>
            <span className="media-preview-action">Upload</span>
          </div>
          <h2>Wedding gallery</h2>
          <p>Original media · Collection</p>
          <div className="media-preview-grid">
            {media.map((name, index) => (
              <article key={name}>
                <MediaIllustration variant={index} />
                <strong>{name}</strong>
                <small>Original photos</small>
              </article>
            ))}
          </div>
          <p className="media-preview-label">Illustrative preview</p>
        </div>
      </div>
    </div>
  );
}
