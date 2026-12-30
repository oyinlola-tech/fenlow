import Link from "next/link";
import "../../app/styles/media-types.css";
import { COPY_LOCATIONS } from "../../content/sections";
import { Icon } from "../icon";

const MEDIA_ICONS = [
  "camera",
  "images",
  "video",
  "file",
  "layers",
  "users",
  "camera",
  "download",
  "layers",
  "folder",
  "film",
  "images",
  "music",
  "film",
  "images",
  "download",
  "folder",
];

export function CopyWall() {
  return (
    <section className="media-types shell" aria-labelledby="media-types-title">
      <div className="media-types-heading">
        <p className="console-kicker">Media library</p>
        <h2 id="media-types-title" className="text-h2">
          A place for every file.
        </h2>
        <p>Organize originals, edits and deliveries in one workspace.</p>
      </div>
      <ul className="media-types-grid">
        {COPY_LOCATIONS.map((label, index) => (
          <li key={label}>
            <Link href="/product/library" className="media-type-link">
              <span className="media-type-icon">
                <Icon name={MEDIA_ICONS[index]} size={19} />
              </span>
              <span>{label}</span>
              <Icon name="arrow-up-right" size={15} className="media-type-arrow" />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
