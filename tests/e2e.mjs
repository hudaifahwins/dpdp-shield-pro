import { spawn } from "node:child_process";
import { chromium } from "playwright";

const PORT = 18080;
const BASE = `http://127.0.0.1:${PORT}`;

const server = spawn("./bin/rakshak.exe", [], {
  env: {
    ...process.env,
    RAKSHAK_LISTEN_ADDR: `127.0.0.1:${PORT}`,
    RAKSHAK_DEV_EMBEDDED: "true",
    RAKSHAK_SQLITE_PATH: ":memory:",
  },
  stdio: "ignore",
});

async function waitHealth() {
  for (let i = 0; i < 40; i++) {
    try {
      const r = await fetch(`${BASE}/healthz`);
      if (r.ok) return;
    } catch {}
    await new Promise((res) => setTimeout(res, 150));
  }
  throw new Error("Server did not become healthy");
}

function isPurple(rgb) {
  const m = rgb.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)/);
  if (!m) return false;
  const [, r, g, b] = m.map(Number);
  // Purple/indigo has high R and B with significantly lower G
  return r > 90 && b > 140 && g < 90 && Math.abs(r - b) < 110;
}

try {
  await waitHealth();

  // Check evidence-pack & dpdp-consent.js
  const evRes = await fetch(`${BASE}/api/v1/reports/evidence-pack`);
  if (!evRes.ok) throw new Error(`Evidence pack failed: ${evRes.status}`);
  const evHtml = await evRes.text();
  if (!evHtml.includes("Rakshak AI")) throw new Error("Evidence pack missing title");

  const jsRes = await fetch(`${BASE}/dpdp-consent.js`);
  if (!jsRes.ok) throw new Error(`dpdp-consent.js failed: ${jsRes.status}`);

  const browser = await chromium.launch();
  const routes = ["/", "/proxy", "/audit", "/redactor", "/notices", "/dsar", "/breaches", "/privacy-portal"];
  const viewports = [
    { width: 1440, height: 900 },
    { width: 390, height: 844 },
  ];

  for (const vp of viewports) {
    const context = await browser.newContext({ viewport: vp });
    const page = await context.newPage();
    const consoleErrors = [];
    const pageErrors = [];
    page.on("console", (msg) => {
      if (msg.type() === "error") consoleErrors.push(msg.text());
    });
    page.on("pageerror", (err) => pageErrors.push(String(err)));

    for (const route of routes) {
      await page.goto(`${BASE}${route}`, { waitUntil: "networkidle" });
      await page.waitForTimeout(300);

      if (vp.width === 1440 && (route === "/" || route === "/proxy" || route === "/audit")) {
        const name = route === "/" ? "overview" : route.slice(1);
        await page.screenshot({
          path: `C:/Users/Admin/.gemini/antigravity/brain/7c74f23f-c5aa-4464-942a-432b95d69e17/shot_${name}.png`,
          fullPage: false,
        });
      }

      const overflow = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
      if (overflow) throw new Error(`Horizontal overflow at ${route} (${vp.width}x${vp.height})`);

      const bodyLen = await page.evaluate(() => document.body.innerText.trim().length);
      if (bodyLen < 40) throw new Error(`Empty pane at ${route} (${vp.width}x${vp.height})`);

      const purpleHits = await page.evaluate(() => {
        const hits = [];
        for (const el of document.querySelectorAll("button, a, span, div")) {
          const st = getComputedStyle(el);
          if (st.backgroundImage && st.backgroundImage.includes("gradient")) hits.push(st.backgroundImage);
          for (const c of [st.backgroundColor, st.color]) {
            const m = c.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)/);
            if (m) {
              const r = +m[1], g = +m[2], b = +m[3];
              if (r > 95 && b > 150 && g < 85) hits.push(c);
            }
          }
        }
        return hits;
      });
      if (purpleHits.length > 0) {
        throw new Error(`Purple/gradient accent detected at ${route}: ${purpleHits.slice(0, 3).join(", ")}`);
      }
    }

    if (consoleErrors.length > 0) throw new Error(`Console errors (${vp.width}): ${consoleErrors.join(" | ")}`);
    if (pageErrors.length > 0) throw new Error(`Page errors (${vp.width}): ${pageErrors.join(" | ")}`);
    await context.close();
  }

  await browser.close();
  console.log("PLAYWRIGHT_E2E_ALL_GATES_PASSED");
} finally {
  server.kill();
}
