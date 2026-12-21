import {
  CORE,
  INTERFACES,
  OPERATIONS,
  REGISTRY_CHIPS,
  type PlatformItem,
} from "../../content/platform";
import { PLATFORM } from "../../content/sections";
import { SmartLink } from "../button-link";
import { Icon } from "../icon";
import { PlatformList } from "./platform-list";

const CX = 596;
const CY = 640;

function at(radius: number, angle: number) {
  const rad = (angle * Math.PI) / 180;
  return {
    left: `calc(var(--p) * ${CX + radius * Math.cos(rad)})`,
    top: `calc(var(--p) * ${CY - radius * Math.sin(rad)})`,
  };
}

function disc(radius: number) {
  return {
    left: `calc(var(--p) * ${CX - radius})`,
    top: `calc(var(--p) * ${CY - radius})`,
    width: `calc(var(--p) * ${radius * 2})`,
    height: `calc(var(--p) * ${radius * 2})`,
  };
}

function Node({ item, radius, variant }: { item: PlatformItem; radius: number; variant: string }) {
  return (
    <SmartLink href={item.href} className={`orb-node is-${variant}`} aria-label={item.label}>
      <span className="orb-node-inner" style={at(radius, item.angle)}>
        <span className="orb-node-icon">
          <Icon name={item.icon} />
        </span>
        <span className="orb-node-label">{item.label}</span>
      </span>
    </SmartLink>
  );
}

function spoke(angle: number) {
  const rad = (angle * Math.PI) / 180;
  const point = (r: number) => `${CX + r * Math.cos(rad)} ${CY - r * Math.sin(rad)}`;
  return `M ${point(330)} L ${point(520)}`;
}

export function PlatformRings() {
  return (
    <section id="platform" className="platform">
      <h2 className="text-h1 platform-title">
        {PLATFORM.title[0]}
        <br />
        {PLATFORM.title[1]}
      </h2>
      <div className="platform-container">
        <div className="platform-stage">
          <span className="orb orb-outer" style={disc(596)} />
          <span className="orb orb-white" style={disc(520)} />
          <svg className="orb-spokes" viewBox="0 0 1192 640" aria-hidden="true">
            <path d={`${spoke(135)} ${spoke(90)} ${spoke(45)}`} />
          </svg>
          <span className="orb orb-ops" style={disc(330)} />
          <span className="orb orb-orbit" style={disc(258)} />
          <span className="orb orb-core" style={disc(190)} />
          <div className="orb-ops-copy" style={at(286, 90)}>
            <p className="orb-ops-label">{PLATFORM.operationalLabel}</p>
            <p className="orb-ops-body">{PLATFORM.operationalBody}</p>
          </div>
          {INTERFACES.map((item) => (
            <Node key={item.label} item={item} radius={558} variant="interface" />
          ))}
          {CORE.map((item) => (
            <Node key={item.label} item={item} radius={430} variant="core" />
          ))}
          {OPERATIONS.map((item) => (
            <Node key={item.label} item={item} radius={258} variant="ops" />
          ))}
          <div className="orb-registry" style={at(150, 90)}>
            <Icon name="fingerprint" />
            <span>{PLATFORM.registry}</span>
          </div>
          <div className="orb-marquee" aria-hidden="true">
            {REGISTRY_CHIPS.map((row, index) => (
              <div key={index} className="orb-marquee-row" data-reverse={index % 2 === 1}>
                {[...row, ...row].map((chip, chipIndex) => (
                  <span key={chipIndex}>{chip}</span>
                ))}
              </div>
            ))}
          </div>
        </div>
      </div>
      <PlatformList />
    </section>
  );
}
