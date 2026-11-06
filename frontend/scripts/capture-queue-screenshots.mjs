import { chromium } from "playwright";
import { mkdir } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const base = "http://127.0.0.1:5173";
const outDir = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "qa-screenshots");
const widths = [360, 768, 1280];
const pages = [
  { slug: "queue-idle", path: "/__dev/queue-idle" },
  { slug: "queue-search", path: "/__dev/queue-search" },
];

await mkdir(outDir, { recursive: true });
const browser = await chromium.launch({
  executablePath: "/usr/bin/chromium",
  args: ["--no-sandbox"],
});
for (const w of widths) {
  const context = await browser.newContext({ viewport: { width: w, height: 800 } });
  const page = await context.newPage();
  for (const { slug, path: p } of pages) {
    await page.goto(`${base}${p}`, { waitUntil: "networkidle" });
    await page.waitForTimeout(500);
    await page.screenshot({ path: path.join(outDir, `${slug}-${w}.png`), fullPage: true });
  }
  await context.close();
}
await browser.close();
console.log("Saved to", outDir);
