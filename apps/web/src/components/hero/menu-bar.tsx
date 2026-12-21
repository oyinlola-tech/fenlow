import { REQUEST_ID } from "../../content/demo";
import { Icon } from "../icon";
import { LogoMark } from "../logo";

export function MenuBar() {
  return (
    <div className="menu-bar" aria-hidden="true">
      <div className="menu-bar-left">
        <LogoMark size={14} />
        <strong>Fenlow</strong>
        <span>File</span>
        <span>Edit</span>
        <span>View</span>
        <span>Window</span>
      </div>
      <div className="menu-bar-notch">
        <span className="notch-chip">
          <LogoMark size={10} invert />
          {REQUEST_ID}
        </span>
        <span className="notch-icons">
          <Icon name="scan" size={10} />
          <Icon name="shield-check" size={10} />
        </span>
      </div>
      <div className="menu-bar-right">
        <Icon name="network" size={12} />
        <span>Mon Dec 14</span>
        <span>3:33 PM</span>
      </div>
    </div>
  );
}
