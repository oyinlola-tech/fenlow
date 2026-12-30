import { SitePage } from "../../../components/site-page";
import type { Metadata } from "next";
import { GuestUpload } from "../../../components/workspace/guest-upload";

export const metadata: Metadata = { title: "Client upload | Fenlow", referrer: "no-referrer" };

export default async function UploadPage({ params }: { params: Promise<{ token: string }> }) {
  const { token } = await params;
  return (
    <SitePage showCta={false}>
      <GuestUpload token={token} />
    </SitePage>
  );
}
