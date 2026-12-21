import { docs, type ProductPage } from "./product-page-types";
import { ENGINE_PAGES } from "./product-pages-engine";
export type { Feature, ProductPage } from "./product-page-types";
const INTERFACE_PAGES: ProductPage[] = [
  {
    slug: "dashboard",
    name: "Dashboard",
    icon: "layout",
    kind: "Interface",
    title: "A dashboard concept for creative workspaces",
    subtitle:
      "Explore an illustrative workspace for media collections, deliveries, uploads and storage. The preview uses sample data.",
    visual: "dashboard",
    features: [
      {
        icon: "database",
        title: "Media library",
        body: "Browse originals and previews in folders and collections.",
      },
      {
        icon: "git",
        title: "Collections",
        body: "Arrange photos and videos into client galleries.",
      },
      {
        icon: "message",
        title: "Team collaboration",
        body: "Invite workspace members, assign roles and discuss media in conversations.",
      },
      {
        icon: "receipt",
        title: "Storage usage",
        body: "See workspace capacity and billing controls.",
      },
    ],
    steps: [
      "Choose a workspace",
      "Upload and organize media",
      "Prepare a private delivery",
      "Review access and activity",
    ],
    docs: [docs.dashboard, docs.quickstart],
  },
  {
    slug: "upload-requests",
    name: "Upload requests",
    icon: "terminal",
    kind: "Interface",
    title: "Collect client files through a request link",
    subtitle:
      "The upload request concept lets clients send original footage or photos without creating an account. The terminal is an illustrative interface.",
    visual: "terminal",
    features: [
      {
        icon: "plug",
        title: "Request details",
        body: "Provide a title and instructions for the client.",
      },
      {
        icon: "database",
        title: "File restrictions",
        body: "Set permitted types, file count and maximum size.",
      },
      {
        icon: "file",
        title: "Guest access",
        body: "Share a link with an expiration and optional password.",
      },
      {
        icon: "scan",
        title: "Upload progress",
        body: "Show transfer progress and confirmation after validation.",
      },
    ],
    steps: [
      "Create an upload request",
      "Configure limits and expiration",
      "Send the link to the client",
      "Review submitted files",
    ],
    docs: [docs.quickstart, docs.concepts],
  },
];
export const PRODUCT_PAGES: ProductPage[] = [...INTERFACE_PAGES, ...ENGINE_PAGES];
export const productHref = (slug: string) => `/product/${slug}`;
