import type { Metadata } from "next";
import { InteractiveDemo } from "../../components/hero/interactive-demo";
import { SitePage } from "../../components/site-page";

export const metadata: Metadata = { title: "Workspace demo — Fenlow" };

export default function ConsolePage() {
  return (
    <SitePage mainClassName="demo-page-main">
      <p className="console-kicker">Product walkthrough</p>
      <h1 className="text-h1-60">Explore the workspace</h1>
      <p className="text-secondary">Browse sample media, client deliveries and access events.</p>
      <InteractiveDemo />
    </SitePage>
  );
}
