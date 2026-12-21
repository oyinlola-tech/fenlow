import { docs, type ProductPage } from "./product-page-types";
export const ENGINE_PAGES: ProductPage[] = [
  {
    slug: "library",
    name: "Media library",
    icon: "git",
    kind: "Media workflow",
    title: "A home for original creative files",
    subtitle:
      "The library concept organizes photos, videos and project assets into folders and collections while preserving original files.",
    visual: "card",
    features: [
      {
        icon: "file",
        title: "Original media",
        body: "Keep camera files unchanged and use separate derivatives for previews.",
      },
      {
        icon: "network",
        title: "Collections",
        body: "Group files into galleries ready for a client delivery.",
      },
      { icon: "scan", title: "Find files", body: "Search by name and filter by media type." },
      {
        icon: "lock",
        title: "Workspace access",
        body: "Limit library access to authorized workspace members.",
      },
    ],
    steps: [
      "Upload original files",
      "Browse and organize folders",
      "Create a collection",
      "Prepare a client delivery",
    ],
    docs: [docs.dashboard, docs.quickstart],
  },
  {
    slug: "delivery",
    name: "Client delivery",
    icon: "file",
    kind: "Media workflow",
    title: "Deliver a collection through a private link",
    subtitle:
      "The delivery concept lets a workspace member share selected originals with a client who can preview and download without an account.",
    visual: "card",
    features: [
      {
        icon: "shield",
        title: "Private links",
        body: "Share only selected files with a randomly generated link.",
      },
      {
        icon: "file",
        title: "Delivery messages",
        body: "Add a title and instructions for the recipient.",
      },
      {
        icon: "download",
        title: "Original downloads",
        body: "Allow individual downloads or a collection archive when enabled.",
      },
      {
        icon: "alert",
        title: "Access lifecycle",
        body: "Set expiration and revoke links when access is no longer needed.",
      },
    ],
    steps: [
      "Select files or a collection",
      "Set the message and permissions",
      "Create and send the link",
      "Client previews and downloads",
    ],
    docs: [docs.deletion, docs.verification],
  },
  {
    slug: "sharing",
    name: "Share settings",
    icon: "scan",
    kind: "Media workflow",
    title: "Give each guest the right access",
    subtitle:
      "Sharing settings describe how a recipient can access a specific delivery without opening the workspace to guests.",
    visual: "card",
    features: [
      {
        icon: "lock",
        title: "Optional passwords",
        body: "Require a password when the sender chooses to protect a link.",
      },
      {
        icon: "scan",
        title: "Email verification",
        body: "Optionally verify the recipient before granting access.",
      },
      {
        icon: "history",
        title: "Expiration",
        body: "Stop authorizing new access after a link expires or is revoked.",
      },
      {
        icon: "shield",
        title: "Scoped permissions",
        body: "Control previews and original downloads for each delivery.",
      },
    ],
    steps: [
      "Select a delivery",
      "Choose access requirements",
      "Set expiration and permissions",
      "Review sharing activity",
    ],
    docs: [docs.verification, docs.concepts],
  },
  {
    slug: "billing",
    name: "Storage and billing",
    icon: "receipt",
    kind: "Workspace control",
    title: "Manage capacity and spending",
    subtitle:
      "The billing concept supports fixed storage quotas and time weighted usage with configurable spending limits. The workspace owner manages funding.",
    visual: "card",
    features: [
      {
        icon: "database",
        title: "Fixed capacity",
        body: "The proposed price is ₦1,000 per GB of purchased capacity per month. Trial workspaces share 2 GB across up to five members.",
      },
      {
        icon: "scroll",
        title: "Usage billing",
        body: "Measure storage over time with a maximum allowance and a hard spending cap checked before accepting uploads.",
      },
      {
        icon: "shield-check",
        title: "Upload limits",
        body: "Reserve capacity before uploads to enforce the configured limits.",
      },
      {
        icon: "receipt",
        title: "Payment options",
        body: "Fund workspace billing through automatic card payments or prepaid balance.",
      },
    ],
    steps: [
      "Review workspace usage",
      "Choose a billing mode",
      "Configure funding and limits",
      "Review invoices and transactions",
    ],
    docs: [docs.receipts, docs.limits],
  },
];
