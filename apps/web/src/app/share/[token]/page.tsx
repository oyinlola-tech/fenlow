import { SitePage } from "../../../components/site-page";
import type { Metadata } from "next";
import { SharedDelivery } from "../../../components/workspace/shared-delivery";

export const metadata: Metadata = { title: "Shared delivery | Fenlow", referrer: "no-referrer" };

export default async function SharePage({ params }: { params: Promise<{ token: string }> }) {
  const { token } = await params;
  return (
    <SitePage showCta={false}>
      <SharedDelivery token={token} />
    </SitePage>
  );
}
