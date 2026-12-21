import type { Feature } from "./product-pages";
export type SolutionPage = {
  slug: string;
  name: string;
  icon: string;
  title: string;
  subtitle: string;
  pains: string[];
  outcomes: Feature[];
  products: string[];
  scenario: string;
};
export const SOLUTION_PAGES: SolutionPage[] = [
  {
    slug: "photographers",
    name: "Photographers",
    icon: "lock",
    title: "Deliver full resolution galleries",
    subtitle:
      "Give clients a private gallery link to preview their photos and download the originals without creating an account.",
    pains: [
      "Messaging apps can compress images",
      "Large galleries are awkward to send as attachments",
      "Clients need a simple way to find their photos",
    ],
    outcomes: [
      {
        icon: "file",
        title: "Original photos",
        body: "Preserve the files uploaded from your camera.",
      },
      {
        icon: "git",
        title: "Collections",
        body: "Organize photos into galleries for each delivery.",
      },
      {
        icon: "lock",
        title: "Private access",
        body: "Set expiration and optional password protection.",
      },
      {
        icon: "download",
        title: "Client downloads",
        body: "Allow guests to download the originals.",
      },
    ],
    products: ["library", "delivery", "sharing", "dashboard"],
    scenario: "A wedding photographer shares a gallery of 200 original photos with a couple.",
  },
  {
    slug: "editors",
    name: "Video editors",
    icon: "shield",
    title: "Collect footage and deliver final cuts",
    subtitle:
      "Request original camera files through a guest upload link, then prepare private deliveries for review and download.",
    pains: [
      "Camera footage can be too large for email",
      "Interrupted transfers waste time",
      "Footage and final exports can get mixed up",
    ],
    outcomes: [
      {
        icon: "file",
        title: "Upload requests",
        body: "Send clients a link with instructions for their footage.",
      },
      {
        icon: "refresh",
        title: "Resumable transfers",
        body: "Plan for interrupted large uploads to resume.",
      },
      {
        icon: "git",
        title: "Organized files",
        body: "Keep source footage and exports in separate folders.",
      },
      {
        icon: "lock",
        title: "Delivery controls",
        body: "Choose who can preview and download a final cut.",
      },
    ],
    products: ["upload-requests", "library", "delivery", "sharing"],
    scenario:
      "An editor requests original interview footage and shares the finished cut with the client.",
  },
  {
    slug: "studios",
    name: "Creative studios",
    icon: "cpu",
    title: "Keep studio media in one workspace",
    subtitle:
      "Bring creative collaborators together around shared media, collections and workspace storage.",
    pains: [
      "Assets are scattered across individual accounts",
      "Teams need different levels of access",
      "Storage costs grow as projects accumulate",
    ],
    outcomes: [
      {
        icon: "layout",
        title: "Shared workspace",
        body: "Invite members with individual accounts and roles.",
      },
      { icon: "git", title: "Collections", body: "Organize campaign assets for the team." },
      {
        icon: "receipt",
        title: "Storage controls",
        body: "Review capacity and configure spending limits.",
      },
      {
        icon: "shield",
        title: "Member permissions",
        body: "Assign roles appropriate to each collaborator.",
      },
    ],
    products: ["dashboard", "library", "billing", "sharing"],
    scenario:
      "A creative studio organizes campaign assets and sends a private delivery to its client.",
  },
];
export const solutionHref = (slug: string) => `/solutions/${slug}`;
