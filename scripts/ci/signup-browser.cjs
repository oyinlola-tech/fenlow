const { chromium } = require("playwright");

async function main() {
  const browser = await chromium.launch();
  try {
    for (const [theme, scheme, expected] of [
      ["light", "light", "light"], ["dark", "dark", "dark"],
      ["system", "light", "light"], ["system", "dark", "dark"],
    ]) {
      for (const width of [390, 1440]) {
        const context = await browser.newContext({ viewport: { width, height: 900 }, reducedMotion: "reduce", colorScheme: scheme });
        await context.addInitScript((value) => localStorage.setItem("fenlow-theme", value), theme);
        await context.route("**/v1/workspaces", (route) => route.fulfill({
          status: 401, contentType: "application/json",
          headers: { "access-control-allow-origin": "http://localhost:3000", "access-control-allow-credentials": "true" },
          body: '{"error":"unauthenticated"}',
        }));
        await context.route("**/turnstile/v0/api.js?render=explicit", (route) => route.fulfill({
          contentType: "application/javascript",
          body: "window.turnstile = { render: (element, options) => { options.callback('browser-test-token'); return 'test'; }, remove: () => {} };",
        }));
        let submitted = false;
        await context.route("**/v1/auth/register", async (route) => {
          const headers = {
            "access-control-allow-origin": "http://localhost:3000",
            "access-control-allow-credentials": "true",
            "access-control-allow-headers": "content-type, x-fenlow-client, x-fenlow-app-version, x-fenlow-platform",
            "access-control-allow-methods": "POST, OPTIONS",
          };
          if (route.request().method() === "OPTIONS") return route.fulfill({ status: 204, headers });
          submitted = route.request().postDataJSON().turnstileToken === "browser-test-token";
          return route.fulfill({ status: 202, headers, contentType: "application/json", body: '{"status":"verification_required"}' });
        });
        const page = await context.newPage();
        await page.goto("http://localhost:3000/register");
        await page.getByLabel("Name", { exact: true }).fill("Test Creator");
        await page.getByLabel("Email", { exact: true }).fill("creator@example.com");
        await page.getByLabel("Password", { exact: true }).fill("a-long-password-123");
        await page.getByLabel("Confirm password", { exact: true }).fill("a-long-password-123");
        await page.getByRole("button", { name: "Register" }).waitFor();
        await page.waitForFunction(() => {
          const button = [...document.querySelectorAll("button")].find((item) => item.textContent === "Register");
          return button && !button.disabled && document.documentElement.scrollWidth <= window.innerWidth;
        });
        await page.waitForFunction((value) => document.documentElement.dataset.theme === value, expected);
        await page.screenshot({ path: `browser-artifacts/signup-${theme}-${scheme}-${width}.png`, fullPage: true });
        await page.getByRole("button", { name: "Register" }).click();
        await page.getByText("Check your email to verify your account.").waitFor();
        if (!submitted) throw new Error("Signup token missing");
        if (theme !== "system") {
          for (const [name, path] of [
            ["home", "/"],
            ["login", "/login"],
            ["workspace", "/workspace"],
            ["delivery", "/share/visual-review"],
            ["upload", "/upload/visual-review"],
          ]) {
            await page.goto(`http://localhost:3000${path}`);
            await page.getByRole("heading", { level: 1 }).first().waitFor();
            await page.evaluate(() => document.fonts.ready);
            await page.waitForFunction((value) => document.documentElement.dataset.theme === value, expected);
            await page.screenshot({
              path: `browser-artifacts/${name}-${theme}-${width}.png`,
              fullPage: true,
              animations: "disabled",
            });
          }
        }
        await context.close();
      }
    }
  } finally {
    await browser.close();
  }
}

main().catch((error) => { console.error(error); process.exitCode = 1; });
