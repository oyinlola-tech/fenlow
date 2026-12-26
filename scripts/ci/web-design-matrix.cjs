const { chromium } = require("playwright");

const base = "http://localhost:3000";
const routes = new Set([
  "/", "/product", "/solutions", "/console", "/workspace", "/account-security",
  "/login", "/register", "/forgot-password", "/reset-password", "/verify-email",
  "/resend-verification", "/accept-invitation", "/redirect", "/error/404",
  "/share/visual-review", "/upload/visual-review",
]);

async function discover(page) {
  for (const path of ["/product", "/solutions"]) {
    const response = await page.goto(base + path);
    if (!response?.ok()) throw new Error(`Cannot discover ${path}`);
    const links = await page.locator("a[href]").evaluateAll((items) =>
      items.map((item) => item.getAttribute("href")));
    for (const link of links) {
      if (link && /^\/(product|solutions)\/[a-z0-9-]+$/.test(link)) routes.add(link);
    }
  }
}

async function main() {
  const browser = await chromium.launch();
  try {
    const discovery = await browser.newPage();
    await discover(discovery);
    await discovery.close();
    for (const [theme, scheme, expected] of [
      ["light", "light", "light"], ["dark", "dark", "dark"],
      ["system", "light", "light"], ["system", "dark", "dark"],
    ]) {
      for (const width of [390, 1440]) {
        const context = await browser.newContext({
          viewport: { width, height: 900 }, colorScheme: scheme, reducedMotion: "reduce",
        });
        await context.addInitScript((value) => localStorage.setItem("fenlow-theme", value), theme);
        await context.route("**/turnstile/v0/api.js?render=explicit", (route) => route.fulfill({
          contentType: "application/javascript",
          body: "window.turnstile = { render: () => 'review', remove: () => {} };",
        }));
        const page = await context.newPage();
        for (const path of routes) {
          const response = await page.goto(base + path);
          if (!response?.ok()) throw new Error(`${path} returned ${response?.status()}`);
          await page.waitForFunction((value) => document.documentElement.dataset.theme === value, expected);
          await page.evaluate(() => document.fonts.ready);
          const overflow = await page.evaluate(() => document.documentElement.scrollWidth > innerWidth);
          if (overflow) throw new Error(`${path} overflows at ${width}px in ${theme}`);
          const name = path.replace(/^\//, "").replaceAll("/", "-") || "home";
          await page.screenshot({
            path: `browser-artifacts/design-${name}-${theme}-${scheme}-${width}.png`,
            fullPage: true, animations: "disabled",
          });
        }
        await context.close();
      }
    }
  } finally {
    await browser.close();
  }
}

main().catch((error) => { console.error(error); process.exitCode = 1; });
