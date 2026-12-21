import { LogoMark } from "../logo";
import { MediaIllustration } from "./media-illustration";

export function MobileWorkspacePreview() {
  return (
    <div className="mobile-workspace-preview">
      <div className="mobile-preview-chrome">
        <i />
        <i />
        <i />
      </div>
      <div className="mobile-preview-body">
        <div className="mobile-preview-brand">
          <LogoMark size={22} />
          <span>Larkspur Studio</span>
        </div>
        <p className="mobile-preview-crumb">Workspace / Media</p>
        <h2>Wedding gallery</h2>
        <p>Original media · Collection</p>
        <div className="mobile-preview-photos">
          <MediaIllustration variant={0} />
          <MediaIllustration variant={1} />
        </div>
      </div>
    </div>
  );
}
