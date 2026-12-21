"use client";

import { useEffect, useState } from "react";
import type { Product } from "../../content/products";
import { SmartLink } from "../button-link";
import { Icon } from "../icon";
import { ProductMock } from "./product-mock";
import { UI_TIMING } from "../../constants";

export function ProductCard({ product }: { product: Product }) {
  const [tab, setTab] = useState(0);
  const [paused, setPaused] = useState(false);

  useEffect(() => {
    if (paused || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const timer = window.setTimeout(
      () => setTab((current) => (current + 1) % product.tabs.length),
      UI_TIMING.carouselRotationMs,
    );
    return () => window.clearTimeout(timer);
  }, [tab, paused, product.tabs.length]);

  return (
    <article
      className="product-card"
      data-product-card={product.id}
      aria-labelledby={`${product.id}-title`}
    >
      <div className="product-copy">
        <div className="product-text">
          <h3 id={`${product.id}-title`} className="text-h3">
            {product.title}
          </h3>
          <p className="text-body text-secondary">{product.body}</p>
          <SmartLink href={product.link.href} className="text-link">
            {product.link.label}
            <Icon name="arrow" size={16} />
          </SmartLink>
        </div>
        <aside className="principle-card">
          <span className="principle-name">
            <Icon name={product.icon} size={18} />
            {product.principle.author}
          </span>
          <SmartLink
            href={product.principle.href}
            className="principle-link"
            aria-label={`Read more about ${product.name}`}
          >
            <Icon name="arrow-up-right" size={18} />
          </SmartLink>
          <blockquote>“{product.principle.quote}”</blockquote>
          <p className="principle-role">{product.principle.role}</p>
        </aside>
      </div>
      <div
        className="product-visual"
        onMouseEnter={() => setPaused(true)}
        onMouseLeave={() => setPaused(false)}
      >
        <div className="product-panel">
          <ProductMock productId={product.id} tab={product.tabs[tab]} />
        </div>
        <div className="product-tabs" role="tablist" aria-label={`${product.name} views`}>
          {product.tabs.map((item, index) => (
            <button
              key={item.label}
              type="button"
              role="tab"
              aria-selected={index === tab}
              onFocus={() => setPaused(true)}
              onClick={() => {
                setTab(index);
                setPaused(true);
              }}
              className="product-tab"
            >
              <span className="product-tab-label">
                <Icon name={item.icon} size={16} />
                {item.label}
              </span>
              <span className="product-tab-line">
                <span key={`${index}-${tab}`} data-running={index === tab && !paused} />
              </span>
            </button>
          ))}
        </div>
      </div>
    </article>
  );
}
