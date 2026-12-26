import { MediaIllustration } from "./media-illustration";
import { Icon } from "../icon";

export function PhoneWindow() {
  return (
    <div className="phone">
      <div className="phone-screen">
        <div className="phone-status">
          <span>3:33</span>
          <span className="phone-island" />
          <span className="phone-signal" />
        </div>
        <div className="phone-header">
          <Icon name="history" />
          <span>Client gallery</span>
          <span />
        </div>
        <div className="phone-gallery">
          <MediaIllustration variant={0} />
          <p>Wedding gallery</p>
          <small>Original photos · Private link</small>
          <div className="phone-gallery-grid">
            <MediaIllustration variant={1} />
            <MediaIllustration variant={2} />
          </div>
        </div>
        <div className="phone-input">Gallery details</div>
      </div>
    </div>
  );
}
