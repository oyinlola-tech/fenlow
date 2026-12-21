import type { Metadata } from "next";
import { HomeLink } from "../../components/errors/error-actions";
import { ErrorScene } from "../../components/errors/error-scene";
import { ErrorShell } from "../../components/errors/error-shell";
import { RedirectCountdown } from "../../components/errors/redirect-countdown";
import { ERROR_CODE, ERROR_MESSAGES, ERROR_PAGES, REDIRECT_COPY } from "../../errors";
import { UI_TIMING } from "../../constants";
import { isAllowedOutbound } from "../../lib/outbound";

export const metadata: Metadata = { title: "Redirecting — Fenlow", robots: { index: false } };

type Props = { searchParams: Promise<{ to?: string | string[] }> };

export default async function RedirectPage({ searchParams }: Props) {
  const { to } = await searchParams;
  const target = typeof to === "string" ? to : "";
  if (!isAllowedOutbound(target)) {
    return (
      <ErrorShell>
        <ErrorScene
          copy={{
            ...ERROR_PAGES[ERROR_CODE.BAD_REQUEST],
            body: ERROR_MESSAGES.OUTBOUND_LINK_BLOCKED,
          }}
        >
          <HomeLink />
        </ErrorScene>
      </ErrorShell>
    );
  }
  return (
    <ErrorShell>
      <ErrorScene
        copy={{
          ...REDIRECT_COPY,
          body: `${REDIRECT_COPY.body} Destination: ${new URL(target).host}${new URL(target).pathname}`,
        }}
      >
        <RedirectCountdown target={target} seconds={UI_TIMING.outboundRedirectSeconds} />
        <HomeLink label="Stay on Fenlow." />
      </ErrorScene>
    </ErrorShell>
  );
}
