import {
  DEMO_LABEL,
  LINEAGE_EDGES,
  LINEAGE_NODES,
  REQUEST_ID,
  SOURCE_ID,
  VERIFICATION_FEED,
} from "../../content/demo";
import { Icon } from "../icon";
import { LogoMark } from "../logo";

const SIDEBAR = [
  { icon: "layout", label: "Overview" },
  { icon: "database", label: "Library" },
  { icon: "git", label: "Collections", active: true },
  { icon: "file", label: "Deliveries" },
  { icon: "scan", label: "Share settings" },
  { icon: "history", label: "Uploads" },
  { icon: "receipt", label: "Billing" },
  { icon: "scroll", label: "Activity" },
];

const STATE_LABEL = { gone: "Available", pending: "Processing", lingering: "Preview ready" };

function LineageGraph() {
  const byId = new Map(LINEAGE_NODES.map((node) => [node.id, node]));
  return (
    <div className="dash-graph">
      <svg className="dash-edges" viewBox="0 0 100 100" preserveAspectRatio="none">
        {LINEAGE_EDGES.map(([from, to]) => {
          const a = byId.get(from);
          const b = byId.get(to);
          if (!a || !b) return null;
          const mid = (a.y + b.y) / 2;
          return (
            <path
              key={`${from}-${to}`}
              d={`M ${a.x} ${a.y} C ${a.x} ${mid}, ${b.x} ${mid}, ${b.x} ${b.y}`}
              vectorEffect="non-scaling-stroke"
            />
          );
        })}
      </svg>
      {LINEAGE_NODES.map((node) => (
        <div
          key={node.id}
          className="dash-node"
          data-state={node.state}
          style={{ left: `${node.x}%`, top: `${node.y}%` }}
        >
          <span className="dash-node-kind">{node.kind}</span>
          <span className="dash-node-label">{node.label}</span>
          <span className="dash-node-state">{STATE_LABEL[node.state]}</span>
        </div>
      ))}
    </div>
  );
}

function RequestPanel() {
  return (
    <aside className="dash-panel">
      <p className="dash-panel-eyebrow">Client delivery</p>
      <p className="dash-panel-title">{REQUEST_ID}</p>
      <span className="dash-pill is-warn">Link ready</span>
      <ul className="dash-checks">
        {VERIFICATION_FEED.map((row, index) => (
          <li key={index} data-tone={row.tone}>
            <span className="dash-dot" />
            <span>
              <strong>{row.system}</strong>
              <em>{row.check}</em>
            </span>
            <span className="dash-result">{row.result}</span>
          </li>
        ))}
      </ul>
      <div className="dash-tombstone">
        <Icon name="fingerprint" />
        <span>
          <strong>Private link</strong>
          <em>Expires in 7 days</em>
        </span>
      </div>
    </aside>
  );
}

export function DashboardWindow({ standalone = false }: { standalone?: boolean }) {
  return (
    <div className={`win win-light dash ${standalone ? "is-standalone" : ""}`}>
      <div className="win-chrome">
        <span className="tl tl-r" />
        <span className="tl tl-y" />
        <span className="tl tl-g" />
      </div>
      <div className="win-body dash-body">
        <nav className="dash-sidebar">
          <div className="dash-workspace">
            <LogoMark size={16} />
            <span>
              <strong>Larkspur Studio</strong>
              <em>Studio workspace</em>
            </span>
          </div>
          {SIDEBAR.map((item) => (
            <span key={item.label} className="dash-nav" data-active={item.active ?? false}>
              <Icon name={item.icon} />
              {item.label}
            </span>
          ))}
        </nav>
        <div className="dash-main">
          <div className="dash-topbar">
            <span className="dash-crumbs">
              Library <Icon name="chevron-right" /> <strong>Wedding gallery</strong>
            </span>
            <span className="dash-pill">{SOURCE_ID}</span>
            <span className="dash-pill is-demo">{DEMO_LABEL}</span>
          </div>
          <div className="dash-content">
            <LineageGraph />
            <RequestPanel />
          </div>
        </div>
      </div>
    </div>
  );
}
