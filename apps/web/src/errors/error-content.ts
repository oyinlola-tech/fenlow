export type ErrorCopy = { code: string; label: string; title: [string, string]; body: string };
export const ERROR_PAGES: Record<string, ErrorCopy> = {
  "400": {
    code: "400",
    label: "Bad request",
    title: ["That request didn’t make sense.", "Check the link and try again."],
    body: "Something in the request was malformed. Check the address and try again.",
  },
  "401": {
    code: "401",
    label: "Sign in required",
    title: ["Sign in to your workspace.", "Your media will be here."],
    body: "This page requires a signed in workspace member.",
  },
  "403": {
    code: "403",
    label: "Forbidden",
    title: ["This media is private.", "Access is restricted."],
    body: "Your current permissions do not grant access to this resource.",
  },
  "404": {
    code: "404",
    label: "Not found",
    title: ["This page is missing.", "Let’s find your way back."],
    body: "The address could not be found. Check the link or return to Fenlow.",
  },
  "408": {
    code: "408",
    label: "Request timeout",
    title: ["That request took too long.", "Give it another try."],
    body: "The server stopped waiting for the request to finish.",
  },
  "410": {
    code: "410",
    label: "Gone",
    title: ["This link is no longer available.", "Ask the sender for a new one."],
    body: "The shared link has expired or been retired.",
  },
  "429": {
    code: "429",
    label: "Rate limited",
    title: ["Too many requests.", "Please wait a moment."],
    body: "You’ve hit the request limit for now. Wait a moment, then try again.",
  },
  "500": {
    code: "500",
    label: "Server error",
    title: ["Something broke on our side.", "Try again shortly."],
    body: "An unexpected error occurred. Please try again shortly.",
  },
  "502": {
    code: "502",
    label: "Bad gateway",
    title: ["A service response was invalid.", "Try again shortly."],
    body: "An upstream service returned an invalid response.",
  },
  "503": {
    code: "503",
    label: "Service unavailable",
    title: ["Fenlow is temporarily unavailable.", "Please check back soon."],
    body: "The service is temporarily unavailable. Please try again later.",
  },
  "504": {
    code: "504",
    label: "Gateway timeout",
    title: ["A service took too long.", "Try your request again."],
    body: "An upstream service didn’t answer in time.",
  },
};
export const ERROR_CODES = Object.keys(ERROR_PAGES);
export const ERROR_MESSAGES = {
  OUTBOUND_LINK_BLOCKED: "This external link is not available through Fenlow.",
} as const;
export const ERROR_CODE = {
  BAD_REQUEST: "400",
  UNAUTHORIZED: "401",
  FORBIDDEN: "403",
  NOT_FOUND: "404",
  INTERNAL_SERVER_ERROR: "500",
} as const;
export const REDIRECT_COPY = {
  code: "302",
  label: "Redirecting",
  title: ["You’re leaving Fenlow.", "Your workspace will wait here."] as [string, string],
  body: "We’re sending you to an external site. It isn’t operated by Fenlow.",
};
export const GHOST_CARDS = [
  { label: "Photo", icon: "file", tone: "#f25533" },
  { label: "Gallery", icon: "layers", tone: "#2e4dff" },
  { label: "Video", icon: "network", tone: "#1fa382" },
  { label: "Folder", icon: "database", tone: "#7e22ce" },
  { label: "Collection", icon: "scan", tone: "#be185d" },
  { label: "Upload", icon: "refresh", tone: "#a8280b" },
  { label: "Delivery", icon: "message", tone: "#f59e0b" },
  { label: "Preview", icon: "sparkles", tone: "#0ea5e9" },
  { label: "Client", icon: "users", tone: "#6366f1" },
  { label: "Storage", icon: "server", tone: "#525252" },
  { label: "Access", icon: "fingerprint", tone: "#161618" },
  { label: "Billing", icon: "receipt", tone: "#dd340d" },
];
