const { chromium } = require("playwright");

async function main() {
  const browser = await chromium.launch();
  try {
    for (const [theme, scheme, expected] of [
      ["light", "light", "light"],
      ["dark", "dark", "dark"],
      ["system", "light", "light"],
      ["system", "dark", "dark"],
    ]) {
      for (const width of [390, 1440]) {
        const context = await browser.newContext({
          viewport: { width, height: 900 },
          colorScheme: scheme,
          reducedMotion: "reduce",
        });
        await context.addInitScript((value) => localStorage.setItem("fenlow-admin-theme", value), theme);
        const page = await context.newPage();
        page.on("pageerror", (error) => console.error("Admin browser error:", error));
        await page.goto("http://127.0.0.1:1420");
        await page.getByRole("heading", { name: "Staff sign in" }).waitFor();
        await page.waitForFunction((value) => document.documentElement.dataset.theme === value, expected);
        const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
        if (overflow) throw new Error("Admin layout overflows viewport");
        await page.screenshot({ path: `browser-artifacts/admin-${theme}-${scheme}-${width}.png`, fullPage: true });
        await context.close();
      }
    }
  } finally {
    await browser.close();
  }
}

main().catch((error) => { console.error(error); process.exitCode = 1; });
