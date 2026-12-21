import type { Metadata } from "next";
import { HomeLink, SecondaryLinks } from "../components/errors/error-actions";
import { ErrorScene } from "../components/errors/error-scene";
import { ErrorShell } from "../components/errors/error-shell";
import { ERROR_CODE, ERROR_PAGES } from "../errors";

export const metadata: Metadata = { title: "Page not found — Fenlow" };

export default function NotFound() {
  return (
    <ErrorShell>
      <ErrorScene copy={ERROR_PAGES[ERROR_CODE.NOT_FOUND]}>
        <HomeLink />
        <SecondaryLinks />
      </ErrorScene>
    </ErrorShell>
  );
}
