import type { ErrorCopy } from "../../errors";
import { GhostCarousel } from "./ghost-carousel";

type ErrorSceneProps = { copy: ErrorCopy; children: React.ReactNode; note?: React.ReactNode };

export function ErrorScene({ copy, children, note }: ErrorSceneProps) {
  return (
    <section className="error-scene" aria-labelledby="error-title">
      <span className="error-code" aria-hidden="true">
        {copy.code}
      </span>
      <p className="error-label">
        {copy.code} · {copy.label}
      </p>
      <h1 id="error-title" className="error-title">
        {copy.title[0]}
        <br />
        {copy.title[1]}
      </h1>
      <GhostCarousel />
      <p className="error-body">{copy.body}</p>
      {note}
      <div className="error-actions">{children}</div>
    </section>
  );
}
