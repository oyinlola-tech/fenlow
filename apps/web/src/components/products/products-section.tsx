import { PRODUCTS } from "../../content/products";
import { PRODUCTS_HEADER } from "../../content/sections";
import { ProductCard } from "./product-card";
import { ProductTabBar } from "./product-tab-bar";

export function ProductsSection() {
  return (
    <section id="products" className="products shell">
      <header className="products-header">
        <h2 className="text-h1-60">{PRODUCTS_HEADER.title}</h2>
        <p className="text-body text-secondary">{PRODUCTS_HEADER.body}</p>
      </header>
      <ProductTabBar />
      <div className="products-cards">
        {PRODUCTS.map((product) => (
          <div key={product.id} className="product-slot">
            <div id={product.id} className="product-anchor" aria-hidden="true" />
            <ProductCard product={product} />
          </div>
        ))}
      </div>
    </section>
  );
}
