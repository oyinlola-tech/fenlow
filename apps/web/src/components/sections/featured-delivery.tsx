"use client";

import { useState } from "react";
import { FEATURED } from "../../content/sections";
import { SmartLink } from "../button-link";
import { Icon } from "../icon";
import { Logo } from "../logo";
import { ReceiptPreview } from "./receipt-preview";
import { MediaIllustration } from "../hero/media-illustration";

export function FeaturedDelivery() {
  const [open, setOpen] = useState(false);

  return (
    <section className="featured shell" aria-labelledby="featured-title">
      <div className="featured-copy">
        <div className="featured-head">
          <div className="featured-partners" aria-label={`${FEATURED.partner} and Fenlow`}>
            <span className="featured-partner">{FEATURED.partner}</span>
            <span className="featured-x">×</span>
            <Logo />
          </div>
          <span className="demo-tag">{FEATURED.badge}</span>
          <h2 id="featured-title" className="text-h3">
            {FEATURED.title}
          </h2>
          <p className="featured-body">{FEATURED.body}</p>
        </div>
        <div className="featured-quote">
          <blockquote>“{FEATURED.quote}”</blockquote>
          <p className="featured-author">
            <strong>{FEATURED.author}</strong> {FEATURED.role}
          </p>
          <hr />
          <SmartLink href={FEATURED.link.href} className="text-link is-dark">
            {FEATURED.link.label}
            <Icon name="arrow" size={16} />
          </SmartLink>
        </div>
      </div>
      <div className="featured-media" data-open={open}>
        {open ? (
          <ReceiptPreview onClose={() => setOpen(false)} />
        ) : (
          <>
            <div className="featured-photo">
              <MediaIllustration variant={0} />
            </div>
            <button type="button" className="featured-play" onClick={() => setOpen(true)}>
              <Icon name="play" size={16} />
              {FEATURED.action}
              <span>{FEATURED.duration}</span>
            </button>
          </>
        )}
      </div>
    </section>
  );
}
