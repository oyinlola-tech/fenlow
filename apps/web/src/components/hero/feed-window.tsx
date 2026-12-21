import { REQUEST_ID, VERIFICATION_FEED } from "../../content/demo";
import { Icon } from "../icon";
import { LogoMark } from "../logo";

export function FeedWindow() {
  return (
    <div className="win win-light feed">
      <div className="win-chrome">
        <span className="tl tl-r" />
        <span className="tl tl-y" />
        <span className="tl tl-g" />
      </div>
      <div className="win-body feed-body">
        <p className="feed-title">#{REQUEST_ID.toLowerCase()}-delivery</p>
        <div className="feed-message">
          <span className="feed-avatar">
            <LogoMark size={14} invert />
          </span>
          <div>
            <p className="feed-author">
              fenlow <span>APP</span>
            </p>
            <p className="feed-text">
              Gallery <strong>DLV-0142</strong> is ready. Original downloads are enabled.
            </p>
          </div>
        </div>
        <ul className="feed-list">
          {VERIFICATION_FEED.map((row, index) => (
            <li key={index} data-tone={row.tone}>
              <Icon
                name={row.tone === "ok" ? "check" : row.tone === "warn" ? "refresh" : "alert"}
              />
              <span className="feed-system">{row.system}</span>
              <span className="feed-check">{row.check}</span>
              <span className="feed-result">{row.result}</span>
            </li>
          ))}
        </ul>
        <div className="feed-composer">Add a delivery note…</div>
      </div>
    </div>
  );
}
