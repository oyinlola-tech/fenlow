import { REPOSITORY_URL } from "../constants";
export { REPOSITORY_URL } from "../constants";

export const LINKS = {
  home: "/",
  repository: REPOSITORY_URL,
  docs: "/product",
  quickstart: "/product",
  concepts: "/#how-it-works",
  dashboardDocs: "/product/dashboard",
  cliDocs: "/product/upload-requests",
  lineageDocs: "/product/library",
  deletionDocs: "/product/delivery",
  verificationDocs: "/product/sharing",
  resurrectionDocs: "/product/sharing",
  receiptsDocs: "/product/billing",
  connectorsDocs: "/product",
  securityDocs: "/product/sharing",
  limitsDocs: "/product/billing",
  availability: "/product",
  faq: "/product",
  howItWorks: "/#how-it-works",
  platform: "/#platform",
  tombstones: "/#tombstones",
  lineage: "/product/library",
  deletion: "/product/delivery",
  verification: "/product/sharing",
  receipts: "/product/billing",
  products: "/product",
  dashboard: "/product/dashboard",
  cli: "/product/upload-requests",
  lineagePage: "/product/library",
  deletionPage: "/product/delivery",
  verificationPage: "/product/sharing",
  receiptsPage: "/product/billing",
  solutions: "/solutions",
  privacy: "/solutions/photographers",
  security: "/solutions/editors",
  aiPlatform: "/solutions/studios",
} as const;
export type NavLink = { label: string; href: string; description?: string; icon?: string };
export type NavGroup = { label: string; items: NavLink[] };
export type NavEntry = { label: string; href?: string; groups?: NavGroup[]; icon: string };
export const NAVIGATION: NavEntry[] = [
  {
    label: "Product",
    icon: "layers",
    groups: [
      {
        label: "Workspace",
        items: [
          {
            label: "Dashboard",
            href: LINKS.dashboard,
            description: "Explore the workspace preview",
            icon: "layout",
          },
          {
            label: "Media library",
            href: LINKS.lineagePage,
            description: "Organize original files and collections",
            icon: "git",
          },
          {
            label: "Client delivery",
            href: LINKS.deletionPage,
            description: "Send media through private links",
            icon: "file",
          },
        ],
      },
      {
        label: "Sharing and storage",
        items: [
          {
            label: "Share settings",
            href: LINKS.verificationPage,
            description: "Control access and downloads",
            icon: "lock",
          },
          {
            label: "Upload requests",
            href: LINKS.cli,
            description: "Collect original files from guests",
            icon: "scan",
          },
          {
            label: "Storage and billing",
            href: LINKS.receiptsPage,
            description: "Explore quotas and spending limits",
            icon: "receipt",
          },
        ],
      },
    ],
  },
  {
    label: "Solutions",
    icon: "shield",
    groups: [
      {
        label: "Creative teams",
        items: [
          {
            label: "Photographers",
            href: LINKS.privacy,
            description: "Deliver full resolution galleries",
            icon: "lock",
          },
          {
            label: "Video editors",
            href: LINKS.security,
            description: "Request and exchange original footage",
            icon: "shield",
          },
          {
            label: "Creative studios",
            href: LINKS.aiPlatform,
            description: "Collaborate in a shared workspace",
            icon: "cpu",
          },
        ],
      },
    ],
  },
  {
    label: "Resources",
    icon: "book",
    groups: [
      {
        label: "Explore Fenlow",
        items: [
          {
            label: "Introduction",
            href: LINKS.docs,
            description: "Explore the Fenlow product",
            icon: "book",
          },
          {
            label: "Media exchange",
            href: LINKS.howItWorks,
            description: "See the delivery workflow",
            icon: "sparkles",
          },
          {
            label: "Sharing controls",
            href: LINKS.verificationPage,
            description: "Private links and guest access",
            icon: "shield",
          },
        ],
      },
    ],
  },
  { label: "Workspace", icon: "map", href: "/workspace" },
];
export const HEADER_ACTIONS = {
  primary: { label: "Explore Fenlow", href: LINKS.howItWorks },
  secondary: { label: "Explore products", href: LINKS.docs },
};
export const FOOTER_COLUMNS: NavGroup[] = [
  {
    label: "Product",
    items: [
      { label: "Dashboard", href: LINKS.dashboard },
      { label: "Media library", href: LINKS.lineagePage },
      { label: "Client delivery", href: LINKS.deletionPage },
      { label: "Upload requests", href: LINKS.cli },
      { label: "Storage and billing", href: LINKS.receiptsPage },
    ],
  },
  {
    label: "Solutions",
    items: [
      { label: "Photographers", href: LINKS.privacy },
      { label: "Video editors", href: LINKS.security },
      { label: "Creative studios", href: LINKS.aiPlatform },
    ],
  },
  {
    label: "Learn",
    items: [
      { label: "Introduction", href: LINKS.docs },
      { label: "Media exchange", href: LINKS.howItWorks },
      { label: "Share settings", href: LINKS.verificationPage },
    ],
  },
  {
    label: "Workspace",
    items: [
      { label: "Dashboard preview", href: LINKS.dashboard },
      { label: "Billing", href: LINKS.receiptsPage },
      { label: "Access controls", href: LINKS.verificationPage },
    ],
  },
];
export const isExternal = (href: string) => href.startsWith("http");
