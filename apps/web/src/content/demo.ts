export const DEMO_LABEL = "Illustrative preview";
export const REQUEST_ID = "DLV-0142";
export const SOURCE_ID = "GAL-001";
export type LineageNode = {
  id: string;
  label: string;
  kind: string;
  x: number;
  y: number;
  state: "gone" | "pending" | "lingering";
};
export const LINEAGE_NODES: LineageNode[] = [
  { id: "source", label: "Wedding gallery", kind: "Collection", x: 50, y: 14, state: "gone" },
  { id: "parsed", label: "Original files", kind: "Library", x: 50, y: 34, state: "gone" },
  { id: "chunks", label: "Ceremony", kind: "Folder", x: 26, y: 54, state: "gone" },
  { id: "summary", label: "Reception", kind: "Folder", x: 74, y: 54, state: "pending" },
  { id: "vectors", label: "80 photos", kind: "Images", x: 18, y: 76, state: "gone" },
  { id: "search", label: "120 photos", kind: "Images", x: 44, y: 76, state: "pending" },
  { id: "cache", label: "Video clips", kind: "Video", x: 74, y: 76, state: "lingering" },
];
export const LINEAGE_EDGES: [string, string][] = [
  ["source", "parsed"],
  ["parsed", "chunks"],
  ["parsed", "summary"],
  ["chunks", "vectors"],
  ["chunks", "search"],
  ["summary", "cache"],
];
export const CLI_SESSION = [
  { kind: "prompt", text: "Upload queue" },
  { kind: "muted", text: "Larkspur Studio · Wedding gallery" },
  { kind: "text", text: "3 transfers in this collection" },
  { kind: "ok", text: "Ceremony.zip     complete" },
  { kind: "ok", text: "Portraits.zip    complete" },
  { kind: "prompt", text: "Highlights.mov" },
  { kind: "text", text: "Original video · 2.4 GB" },
  { kind: "ok", text: "Part 01          complete" },
  { kind: "ok", text: "Part 02          complete" },
  { kind: "warn", text: "Part 03          uploading" },
  { kind: "muted", text: "Transfer progress: 68%" },
  { kind: "prompt", text: "Resume available" },
];
export const VERIFICATION_FEED = [
  { system: "Originals", check: "200 photos", result: "Ready", tone: "ok" },
  { system: "Previews", check: "Image gallery", result: "Enabled", tone: "ok" },
  { system: "Downloads", check: "Original files", result: "Allowed", tone: "ok" },
  { system: "Access", check: "Private link", result: "7 days", tone: "warn" },
  { system: "Guests", check: "Account required", result: "No", tone: "ok" },
];
export const PHONE_VIEW = {
  greeting: "Hello, Ada,",
  prompt: "your gallery is ready.",
  chips: ["View photos", "Download originals", "Gallery details", "Share settings"],
};
export const PROBLEM_CARDS = [
  { icon: "file", meta: "Client", text: "“Can you send the originals?”", x: 33, y: 8 },
  { icon: "database", meta: "Upload", text: "Photos compressed in chat", x: 0, y: 52 },
  { icon: "refresh", meta: "Transfer", text: "Large video transfer stalled", x: 70, y: 30 },
  { icon: "message", meta: "Delivery", text: "Files scattered across links", x: 49, y: 70 },
];
export const SOLUTION_CARDS = [
  { text: "Original photos uploaded", actor: "fenlow", tone: "accent" },
  { text: "Gallery organized", actor: "Ada", tone: "amber" },
  { text: "Private link created", actor: "fenlow", tone: "accent" },
  { text: "Client downloads originals", actor: "Client", tone: "blue" },
];
