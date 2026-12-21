import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { HomeLink, SecondaryLinks } from "../../../components/errors/error-actions";
import { ErrorScene } from "../../../components/errors/error-scene";
import { ErrorShell } from "../../../components/errors/error-shell";
import { RetryLater } from "../../../components/errors/retry-later";
import { ERROR_CODES, ERROR_PAGES } from "../../../errors";

type Props = { params: Promise<{ code: string }> };

export const dynamicParams = false;

export function generateStaticParams() {
  return ERROR_CODES.map((code) => ({ code }));
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { code } = await params;
  return {
    title: `${code} ${ERROR_PAGES[code]?.label ?? "Error"} — Fenlow`,
    robots: { index: false },
  };
}

export default async function StatusPage({ params }: Props) {
  const { code } = await params;
  const copy = ERROR_PAGES[code];
  if (!copy) notFound();
  const waits = code === "429" || code === "503";
  return (
    <ErrorShell>
      <ErrorScene
        copy={copy}
        note={waits ? <RetryLater seconds={code === "429" ? 30 : 60} /> : null}
      >
        <HomeLink />
        <SecondaryLinks />
      </ErrorScene>
    </ErrorShell>
  );
}
