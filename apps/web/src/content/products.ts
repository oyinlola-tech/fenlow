import { LINKS } from "./site";
export type MockRow = {
  label: string;
  meta?: string;
  tone: "ok" | "warn" | "err" | "muted" | "accent";
};
export type ProductTab = { label: string; icon: string; heading: string; rows: MockRow[] };
export type Product = {
  id: string;
  icon: string;
  name: string;
  title: string;
  body: string;
  link: { label: string; href: string };
  principle: { quote: string; author: string; role: string; href: string };
  tabs: ProductTab[];
};
const principle = (quote: string, author: string, href: string) => ({
  quote,
  author,
  role: "Fenlow product principle",
  href,
});
export const PRODUCTS: Product[] = [
  {
    id: "library",
    icon: "git",
    name: "Media library",
    title: "Organize originals into collections",
    body: "Browse photos, video and project files in workspace folders. Keep the uploaded original intact while using separate previews for fast browsing.",
    link: { label: "Explore the library", href: LINKS.lineagePage },
    principle: principle(
      "Every preview leads back to the original file.",
      "Media library",
      LINKS.lineagePage,
    ),
    tabs: [
      {
        label: "Collection",
        icon: "scan",
        heading: "Wedding gallery",
        rows: [
          { label: "Ceremony", meta: "80 photos", tone: "ok" },
          { label: "Reception", meta: "120 photos", tone: "ok" },
          { label: "Highlights", meta: "3 videos", tone: "accent" },
        ],
      },
      {
        label: "Folders",
        icon: "git",
        heading: "Studio library",
        rows: [
          { label: "Wedding gallery", meta: "Collection", tone: "ok" },
          { label: "Camera originals", meta: "Folder", tone: "ok" },
          { label: "Final exports", meta: "Folder", tone: "muted" },
        ],
      },
      {
        label: "Uploads",
        icon: "alert",
        heading: "Transfer activity",
        rows: [
          { label: "Ceremony photos", meta: "Complete", tone: "ok" },
          { label: "Highlights.mov", meta: "Uploading", tone: "accent" },
        ],
      },
    ],
  },
  {
    id: "delivery",
    icon: "file",
    name: "Client delivery",
    title: "Send a private gallery with one link",
    body: "Prepare a delivery with a title, message and selected files. Set access rules and let clients download original media without registering.",
    link: { label: "Explore client delivery", href: LINKS.deletionPage },
    principle: principle(
      "The client can open a link and receive the originals.",
      "Client delivery",
      LINKS.deletionPage,
    ),
    tabs: [
      {
        label: "Prepare",
        icon: "terminal",
        heading: "Create delivery",
        rows: [
          { label: "Wedding gallery", meta: "200 photos", tone: "ok" },
          { label: "Client message", meta: "Added", tone: "ok" },
        ],
      },
      {
        label: "Access",
        icon: "refresh",
        heading: "Delivery settings",
        rows: [
          { label: "Preview", meta: "Enabled", tone: "ok" },
          { label: "Original downloads", meta: "Allowed", tone: "ok" },
          { label: "Expiration", meta: "7 days", tone: "warn" },
        ],
      },
      {
        label: "Link",
        icon: "lock",
        heading: "Delivery DLV-0142",
        rows: [
          { label: "Private link", meta: "Ready", tone: "ok" },
          { label: "Guest account", meta: "Not required", tone: "ok" },
        ],
      },
    ],
  },
  {
    id: "sharing",
    icon: "scan",
    name: "Share settings",
    title: "Choose how guests access each delivery",
    body: "Configure optional passwords, email verification, expiration and download permissions for each link.",
    link: { label: "Explore share settings", href: LINKS.verificationPage },
    principle: principle(
      "A guest only sees the files shared with them.",
      "Share settings",
      LINKS.verificationPage,
    ),
    tabs: [
      {
        label: "Access",
        icon: "scan",
        heading: "Guest permissions",
        rows: [
          { label: "Gallery preview", meta: "Enabled", tone: "ok" },
          { label: "Original download", meta: "Allowed", tone: "ok" },
          { label: "Workspace access", meta: "Denied", tone: "muted" },
        ],
      },
      {
        label: "Protection",
        icon: "history",
        heading: "Link protection",
        rows: [
          { label: "Password", meta: "Optional", tone: "muted" },
          { label: "Email verification", meta: "Optional", tone: "muted" },
        ],
      },
      {
        label: "Expiry",
        icon: "alert",
        heading: "Link lifecycle",
        rows: [
          { label: "Expires", meta: "In 7 days", tone: "warn" },
          { label: "Revoke link", meta: "Available", tone: "accent" },
        ],
      },
    ],
  },
  {
    id: "billing",
    icon: "receipt",
    name: "Storage and billing",
    title: "Keep storage and spending in view",
    body: "The workspace owner chooses fixed capacity or usage based billing with a hard spending cap. Card payments and prepaid balance are planned funding options.",
    link: { label: "Explore storage and billing", href: LINKS.receiptsPage },
    principle: principle(
      "The workspace owner controls the storage budget.",
      "Workspace billing",
      LINKS.receiptsPage,
    ),
    tabs: [
      {
        label: "Quota",
        icon: "receipt",
        heading: "Workspace storage",
        rows: [
          { label: "Trial capacity", meta: "2 GB", tone: "ok" },
          { label: "Members", meta: "Up to 5", tone: "muted" },
        ],
      },
      {
        label: "Limits",
        icon: "alert",
        heading: "Usage controls",
        rows: [
          { label: "Billing mode", meta: "Pay as you go", tone: "accent" },
          { label: "Spending cap", meta: "Configured", tone: "ok" },
        ],
      },
      {
        label: "Payments",
        icon: "download",
        heading: "Funding options",
        rows: [
          { label: "Automatic card", meta: "Option", tone: "muted" },
          { label: "Prepaid balance", meta: "Option", tone: "muted" },
        ],
      },
    ],
  },
];
