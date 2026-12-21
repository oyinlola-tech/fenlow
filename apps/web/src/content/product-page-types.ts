import { LINKS } from "./site";
export type Feature = { icon: string; title: string; body: string };
export type ProductPage = {
  slug: string;
  name: string;
  icon: string;
  kind: "Interface" | "Media workflow" | "Workspace control";
  title: string;
  subtitle: string;
  visual: "dashboard" | "terminal" | "card";
  features: Feature[];
  steps: string[];
  docs: { label: string; href: string }[];
};
export const docs = {
  quickstart: { label: "Product overview", href: LINKS.quickstart },
  concepts: { label: "Media exchange", href: LINKS.concepts },
  dashboard: { label: "Dashboard", href: LINKS.dashboardDocs },
  cli: { label: "Upload requests", href: LINKS.cliDocs },
  lineage: { label: "Media library", href: LINKS.lineageDocs },
  deletion: { label: "Client delivery", href: LINKS.deletionDocs },
  verification: { label: "Share settings", href: LINKS.verificationDocs },
  receipts: { label: "Billing", href: LINKS.receiptsDocs },
  limits: { label: "Storage limits", href: LINKS.limitsDocs },
  connectors: { label: "Product overview", href: LINKS.connectorsDocs },
};
