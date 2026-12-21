import { LINKS } from "./site";
export type PlatformItem = { label: string; icon: string; href: string; angle: number };
export const INTERFACES: PlatformItem[] = [
  { label: "Client portal", icon: "workflow", href: LINKS.verificationPage, angle: 148 },
  { label: "Upload requests", icon: "terminal", href: LINKS.cli, angle: 118 },
  { label: "Dashboard", icon: "layout", href: LINKS.dashboard, angle: 90 },
  { label: "Library", icon: "server", href: LINKS.lineagePage, angle: 62 },
  { label: "Delivery", icon: "webhook", href: LINKS.deletionPage, angle: 32 },
];
export const CORE: PlatformItem[] = [
  { label: "Collections", icon: "git", href: LINKS.lineagePage, angle: 158 },
  { label: "Sharing", icon: "file", href: LINKS.deletionPage, angle: 112 },
  { label: "Access", icon: "scan", href: LINKS.verificationPage, angle: 68 },
  { label: "Billing", icon: "receipt", href: LINKS.receiptsPage, angle: 22 },
];
export const OPERATIONS: PlatformItem[] = [
  { label: "Storage", icon: "plug", href: LINKS.receiptsPage, angle: 150 },
  { label: "Roles", icon: "shield", href: LINKS.verificationPage, angle: 128 },
  { label: "Activity", icon: "scroll", href: LINKS.dashboard, angle: 52 },
  { label: "Uploads", icon: "refresh", href: LINKS.cli, angle: 30 },
];
export const REGISTRY_CHIPS = [
  ["Photos", "Videos", "RAW", "MP4", "MOV", "JPG", "PNG"],
  ["R2", "B2", "Originals", "Previews", "Folders", "Files", "Albums"],
];
