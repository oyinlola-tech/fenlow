"use client";

import { useEffect, useState } from "react";
import { PRODUCTS } from "../../content/products";
import { Icon } from "../icon";

export function ProductTabBar() {
  const [active, setActive] = useState(PRODUCTS[0].id);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const section = document.getElementById("products");
    const cards = PRODUCTS.map((product) =>
      document.querySelector(`[data-product-card="${product.id}"]`),
    );
    const onScroll = () => {
      if (!section) return;
      const box = section.getBoundingClientRect();
      setVisible(box.top < 120 && box.bottom > 320);
      let current = PRODUCTS[0].id;
      cards.forEach((card, index) => {
        if (card && card.getBoundingClientRect().top < window.innerHeight * 0.5)
          current = PRODUCTS[index].id;
      });
      setActive(current);
    };
    const frame = requestAnimationFrame(onScroll);
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("scroll", onScroll);
    };
  }, []);

  return (
    <div className="product-bar-sticky">
      <div className="product-bar" data-visible={visible}>
        <nav aria-label="Products" className="product-bar-nav">
          {PRODUCTS.map((product) => (
            <a
              key={product.id}
              href={`#${product.id}`}
              aria-current={active === product.id}
              tabIndex={visible ? 0 : -1}
            >
              <span className="product-bar-label">
                <Icon name={product.icon} size={16} />
                {product.name}
              </span>
              <span className="product-bar-line">
                <span />
              </span>
            </a>
          ))}
        </nav>
      </div>
    </div>
  );
}
