import { CORE, INTERFACES, OPERATIONS } from "../../content/platform";
import { PLATFORM } from "../../content/sections";
import { SmartLink } from "../button-link";
import { Icon } from "../icon";

const GROUPS = [
  { label: PLATFORM.interfacesLabel, items: INTERFACES },
  { label: PLATFORM.coreLabel, items: CORE },
  { label: PLATFORM.operationalLabel, items: OPERATIONS },
];

export function PlatformList() {
  return (
    <div className="platform-list">
      {GROUPS.map((group) => (
        <div key={group.label} className="platform-list-group">
          <p className="platform-list-label">{group.label}</p>
          <div className="platform-list-chips">
            {group.items.map((item) => (
              <SmartLink key={item.label} href={item.href} className="platform-chip">
                <Icon name={item.icon} size={14} />
                {item.label}
              </SmartLink>
            ))}
          </div>
        </div>
      ))}
      <div className="platform-list-core">
        <Icon name="fingerprint" size={18} />
        {PLATFORM.registry}
      </div>
    </div>
  );
}
