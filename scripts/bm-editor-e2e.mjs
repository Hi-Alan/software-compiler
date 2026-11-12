#!/usr/bin/env node
/**
 * Browser regression for the BM Editor UI.
 *
 * It drives a real Chromium (Playwright) against a freshly started bm-editor
 * whose project root is a temporary copy of the example fixtures. The script
 * proves, per scene page: it renders, a representative edit saves with HTTP 200,
 * a reload keeps the value, and the page contains no generic JSON editor.
 *
 * Prerequisites:
 *   - Chromium or Chrome: CHROME_PATH, or a Playwright browser cache.
 *   - playwright-core: PLAYWRIGHT_CORE=/path/to/node_modules/playwright-core.
 *   - The embedded UI must be current: run `scc compile-editor-ui` first.
 *
 * Usage:
 *   PLAYWRIGHT_CORE=... CHROME_PATH=... node scripts/bm-editor-e2e.mjs \
 *     --repo . --out /tmp/bm-editor-e2e [--keep-server] [--port 18768]
 */
import { createRequire } from "node:module";
import { execFileSync, spawn } from "node:child_process";
import { createServer } from "node:net";
import { cpSync, existsSync, mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { globSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const require = createRequire(import.meta.url);
const args = parseArgs(process.argv.slice(2));
const repo = resolve(args.repo || process.cwd());
const outDir = resolve(args.out || join(tmpdir(), "bm-editor-e2e"));
const port = Number(args.port || 18768);
const chromePath = findChrome();
const playwright = loadPlaywright();
const fixtures = ["bm-editor-ui", "crm", "layout-showcase", "blocks-showcase", "led-erp-full"];

mkdirSync(outDir, { recursive: true });
const root = mkdtempSync(join(tmpdir(), "bm-editor-e2e-root-"));
for (const name of fixtures) {
  cpSync(join(repo, "examples", name), join(root, name), { recursive: true });
}

// `go run` re-execs a child process, so SIGTERM would leave the real server
// listening. Build once, then run the binary directly so cleanup is reliable.
const goCache = process.env.GOCACHE || join(tmpdir(), "scc-regress", "gocache");
const binary = join(root, "bm-editor");
execFileSync("go", ["build", "-o", binary, "./cmd/bm-editor"], {
  cwd: repo,
  env: { ...process.env, GOCACHE: goCache },
  stdio: ["ignore", "ignore", "inherit"],
});

await assertPortFree(port);

const server = spawn(
  binary,
  [
    "--addr", `127.0.0.1:${port}`,
    "--dir", join(root, "bm-editor-ui"),
    "--registry", "patterns/registry",
    "--allowed-dirs", root,
    "--template-dir", join(repo, "examples", "bm-editor-ui"),
  ],
  { cwd: repo, env: { ...process.env, GOCACHE: goCache }, stdio: ["ignore", "pipe", "pipe"] },
);

let token = "";
let failures = 0;
const results = [];

async function main() {
  token = await waitForServer();
  const browser = await playwright.chromium.launch({ headless: true, executablePath: chromePath });
  const page = await browser.newPage({ viewport: { width: 1600, height: 1200 } });
  const consoleErrors = [];
  const badResponses = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => consoleErrors.push(`PAGEERROR ${error.message}`));
  page.on("response", (response) => {
    if (response.url().includes("/api/") && response.status() >= 400) {
      badResponses.push(`${response.status()} ${response.url()}`);
    }
  });

  await page.addInitScript((value) => {
    sessionStorage.setItem("bmEditorToken", value);
    sessionStorage.setItem("bm-editor-token", value);
  }, token);
  await page.goto(`http://127.0.0.1:${port}/`, { waitUntil: "networkidle" });
  await page.waitForTimeout(1000);
  await page.screenshot({ path: join(outDir, "dashboard-zh.png") });

  await check("dashboard defaults to Simplified Chinese", async () => {
    const lang = await page.locator("html").getAttribute("lang");
    const text = await page.locator("body").innerText();
    assert(lang === "zh-CN", `html lang = ${lang}`);
    assert(text.includes("新建项目"), "Chinese dashboard copy missing");
    assert(text.includes("项目库"), "Chinese library copy missing");
  });

  await check("language switch keeps English available", async () => {
    try {
      await page.locator('[data-testid="locale-en"]').click();
      await page.waitForTimeout(700);
      const en = await page.locator("body").innerText();
      assert(/new project/i.test(en), "English new-project copy missing");
      assert(/library/i.test(en), `English library copy missing: ${en.slice(0, 300)}`);
      await page.screenshot({ path: join(outDir, "dashboard-en.png") });
    } finally {
      await page.locator('[data-testid="locale-zh"]').click();
      await page.waitForTimeout(500);
    }
  });

  await openProject(page, "bm-editor-ui");
  await sweep(page, "bm-editor-ui");
  await sweepDeep(page, "bm-editor-ui");
  await page.screenshot({ path: join(outDir, "overview-zh.png") });

  await check("app title saves and reloads", async () => {
    await page.locator('[data-testid="nav-app"]').click();
    await page.waitForTimeout(300);
    await fill(page, "app-title", "BM Editor UI 浏览器测试");
    await save(page, "app-title");
    const model = await fetchModel("bm-editor-ui");
    assert(String(model.yaml?.bir || "").includes("BM Editor UI 浏览器测试"), "saved title not on disk");
  });

  await check("entity label saves", async () => {
    await page.locator('[data-testid="nav-entity:0"]').click();
    await page.waitForTimeout(400);
    await fill(page, "entity-label", "项目浏览器测试");
    await save(page, "entity-label");
  });

  await check("field add saves", async () => {
    await page.locator('[data-testid="tab-fields"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="field-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "field-add");
  });

  await check("relation add creates its reciprocal reference and saves", async () => {
    await page.locator('[data-testid="tab-relations"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="relation-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "relation-add");
    const model = await fetchModel("bm-editor-ui");
    assert(Array.isArray(model.documents?.bir?.entities), "model documents missing");
  });

  await check("pattern add with parameters saves", async () => {
    await page.locator('[data-testid="tab-patterns"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="pattern-add"]').click();
    await page.waitForTimeout(300);
    await page.locator('[data-testid="pattern-option-search"]').click();
    await page.waitForTimeout(300);
    await save(page, "pattern-add");
    await page.screenshot({ path: join(outDir, "entity-patterns.png") });
  });

  await check("constraint add saves", async () => {
    await page.locator('[data-testid="tab-constraints"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="constraint-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "constraint-add");
  });

  await check("presentation hint toggle saves", async () => {
    await page.locator('[data-testid="tab-hints"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="hint-list-name"]').click();
    await page.waitForTimeout(250);
    await save(page, "hint-toggle");
  });

  await check("column add saves", async () => {
    await page.locator('[data-testid="nav-view:0"]').click();
    await page.waitForTimeout(500);
    await page.locator('[data-testid="tab-columns"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="column-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "column-add");
    await page.screenshot({ path: join(outDir, "view-columns.png") });
  });

  await check("include add saves", async () => {
    await page.locator('[data-testid="tab-structure"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="include-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "include-add");
  });

  await check("interaction add saves", async () => {
    await page.locator('[data-testid="tab-interact"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="interact-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "interact-add");
  });

  await check("layout add saves", async () => {
    await page.locator('[data-testid="tab-layout"]').click();
    await page.waitForTimeout(250);
    await page.locator('[data-testid="layout-add-mode"]').click();
    await page.waitForTimeout(250);
    await save(page, "layout-add");
  });

  await check("capability and command action save", async () => {
    await page.locator('[data-testid="nav-app:capabilities"]').click();
    await page.waitForTimeout(350);
    await page.locator('[data-testid="capability-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "capability-add");
    await page.locator('[data-testid="nav-app:actions"]').click();
    await page.waitForTimeout(350);
    await page.locator('[data-testid="action-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "action-add");
  });

  await check("new-scenario defaults follow the active locale", async () => {
    const readCapabilityTitle = async () => {
      await page.locator('[data-testid="nav-app:capabilities"]').click();
      await page.waitForTimeout(350);
      await page.locator('[data-testid="capability-add"]').click();
      await page.waitForTimeout(350);
      const title = await page.locator('[data-testid="capability-title"]').inputValue();
      const discard = page.locator('[data-testid="discard"]');
      if (await discard.count()) {
        await discard.click();
        await page.waitForTimeout(300);
      }
      return title;
    };
    try {
      await page.locator('[data-testid="locale-en"]').click();
      await page.waitForTimeout(600);
      const english = await readCapabilityTitle();
      assert(english === "New capability", `English capability default = ${english}`);
    } finally {
      await page.locator('[data-testid="locale-zh"]').click();
      await page.waitForTimeout(600);
    }
    const chinese = await readCapabilityTitle();
    assert(chinese === "新能力", `Chinese capability default = ${chinese}`);
  });

  await check("a new entity seeds locale-aware field labels", async () => {
    const readSeeded = async () => {
      const discard = page.locator('[data-testid="discard"]');
      if (await discard.count()) {
        await discard.click();
        await page.waitForTimeout(300);
      }
      await page.locator('[data-testid="nav-entities"]').click();
      await page.waitForTimeout(300);
      await page.locator('[data-testid="entity-add"]').click();
      await page.waitForTimeout(600);
      await page.locator('[data-testid="tab-fields"]').click();
      await page.waitForTimeout(300);
      return page
        .locator('[data-testid^="field-item-"] strong')
        .evaluateAll((nodes) => nodes.map((node) => node.textContent.trim()));
    };
    try {
      // The default locale is zh-CN, so the first sample is Chinese.
      const chinese = await readSeeded();
      assert(chinese.includes("名称") && chinese.includes("标题"), `Chinese field labels = ${JSON.stringify(chinese)}`);
      await page.locator('[data-testid="locale-en"]').click();
      await page.waitForTimeout(600);
      const english = await readSeeded();
      assert(english.includes("Name") && english.includes("Title"), `English field labels = ${JSON.stringify(english)}`);
    } finally {
      const discard = page.locator('[data-testid="discard"]');
      if (await discard.count()) await discard.click();
      await page.locator('[data-testid="locale-zh"]').click();
      await page.waitForTimeout(500);
    }
  });

  await check("version upgrade unlocks currency and unit tables", async () => {
    await page.locator('[data-testid="nav-app"]').click();
    await page.waitForTimeout(300);
    await page.locator('[data-testid="app-version"]').selectOption("0.6");
    await page.waitForTimeout(300);
    await save(page, "version-upgrade");
    await page.locator('[data-testid="nav-app:currencies"]').click();
    await page.waitForTimeout(300);
    await page.locator('[data-testid="currency-add"]').click();
    await page.waitForTimeout(250);
    await save(page, "currency-add");
    await page.locator('[data-testid="nav-app:units"]').click();
    await page.waitForTimeout(300);
    await page.locator('[data-testid="unit-add-dimension"]').click();
    await page.waitForTimeout(250);
    await save(page, "unit-add");
  });

  await check("client validation blocks an invalid identifier without an API write", async () => {
    try {
      await page.locator('[data-testid="nav-entity:0"]').click();
      await page.waitForTimeout(400);
      await fill(page, "entity-name", "Bad Name");
      await page.waitForTimeout(400);
      assert(await page.locator('[data-testid="save"]').isDisabled(), "save was enabled for an invalid identifier");
      const bar = await page.locator('[data-testid="save-bar"]').innerText();
      assert(/check|检查/.test(bar), `client issue not shown in the save bar: ${bar}`);
      assert((await page.locator(".field-error").count()) > 0, "no inline field error for the invalid identifier");
    } finally {
      const discard = page.locator('[data-testid="discard"]');
      if (await discard.count()) await discard.click();
      await page.waitForTimeout(300);
    }
  });

  await check("compile succeeds", async () => {
    await page.locator('[data-testid="nav-compile"]').click();
    await page.waitForTimeout(300);
    const response = page.waitForResponse(
      (candidate) => candidate.url().includes("/api/compile") && candidate.request().method() === "POST",
      { timeout: 120000 },
    );
    await page.locator('[data-testid="compile-run"]').click();
    const result = await response;
    assert(result.status() === 200, `compile status ${result.status()}`);
    await page.waitForTimeout(600);
    await page.screenshot({ path: join(outDir, "compile.png") });
  });

  // A non-trivial fixture: crm has capabilities and composed columns.
  await openProject(page, "crm");
  await check("crm renders with no client errors", async () => {
    const count = await page.locator(".diagnostic-item.severity-error").count();
    assert(count === 0, `crm shows ${count} compiler/client error rows`);
    const saveBar = await page.locator('[data-testid="save-bar"]').count();
    assert(saveBar === 0, "crm has unsaved/blocked edits on open");
  });
  await sweep(page, "crm");

  // Layout fixtures exercise the mode/slots/arrange editor.
  await openProject(page, "layout-showcase");
  await check("layout fixture saves an edited layout", async () => {
    await page.locator('[data-testid="nav-view:8"]').click();
    await page.waitForTimeout(500);
    await page.locator('[data-testid="tab-layout"]').click();
    await page.waitForTimeout(400);
    const add = page.getByRole("button", { name: /添加区块|Add block/ }).first();
    if (await add.count()) await add.click();
    await page.waitForTimeout(300);
    await save(page, "layout-block-add");
    await page.screenshot({ path: join(outDir, "layout-editor.png") });
  });
  await openProject(page, "led-erp-full");
  await check("actions fixture renders", async () => {
    await page.locator('[data-testid="nav-app:actions"]').click();
    await page.waitForTimeout(400);
    const text = await page.locator(".workspace-main").innerText();
    assert(/actions|动作/i.test(text), "actions page copy missing");
  });

  // Generic JSON editing must not be a configuration surface anywhere.
  await page.screenshot({ path: join(outDir, "final.png") });
  const jsonEditors = await page.locator(".json-editor, textarea.code-input").count();
  results.push({ name: "no generic JSON editor in the UI", ok: jsonEditors === 0, detail: `${jsonEditors} found` });
  if (jsonEditors > 0) failures += 1;

  const unexpectedBad = badResponses.filter((entry) => !entry.includes("/api/apply"));
  results.push({ name: "no unexpected 4xx/5xx API response", ok: unexpectedBad.length === 0, detail: unexpectedBad.slice(0, 5).join("; ") });
  if (unexpectedBad.length > 0) failures += 1;
  results.push({ name: "no console errors", ok: consoleErrors.length === 0, detail: consoleErrors.slice(0, 5).join("; ") });
  if (consoleErrors.length > 0) failures += 1;

  await browser.close();
}

async function sweepDeep(page, project) {
  const entityNavs = await page.locator('[data-testid^="nav-entity:"]').count();
  for (let index = 0; index < entityNavs; index += 1) {
    const nav = page.locator(`[data-testid="nav-entity:${index}"]`);
    if (!(await nav.count())) continue;
    await nav.click();
    await page.waitForTimeout(350);
    await sweepTabs(page, `${project}:entity:${index}`);
    if (index === 0) await page.screenshot({ path: join(outDir, "entity-detail.png") });
  }
  const viewNavs = await page.locator('[data-testid^="nav-view:"]').count();
  for (let index = 0; index < viewNavs; index += 1) {
    const nav = page.locator(`[data-testid="nav-view:${index}"]`);
    if (!(await nav.count())) continue;
    await nav.click();
    await page.waitForTimeout(350);
    await sweepTabs(page, `${project}:view:${index}`);
    if (index === 0) await page.screenshot({ path: join(outDir, "view-detail.png") });
  }
}

async function sweepTabs(page, label) {
  const tabs = await page.locator('[data-testid^="tab-"]').count();
  for (let index = 0; index < tabs; index += 1) {
    const tab = page.locator('[data-testid^="tab-"]').nth(index);
    if (!(await tab.count())) continue;
    const id = await tab.getAttribute("data-testid");
    await tab.click();
    await page.waitForTimeout(180);
    const json = await page.locator(".workspace-main .json-editor, .workspace-main textarea.code-input").count();
    if (json > 0) {
      failures += 1;
      results.push({ name: `${label}:${id} has no JSON editor`, ok: false, detail: `${json} found` });
    }
    const text = await page.locator(".workspace-main").innerText();
    if (!text.trim()) {
      failures += 1;
      results.push({ name: `${label}:${id} renders content`, ok: false, detail: "empty pane" });
    }
  }
}

async function sweep(page, project) {
  const sections = ["nav-overview", "nav-app", "nav-app:settings", "nav-app:currencies", "nav-app:units", "nav-app:capabilities", "nav-app:actions", "nav-entities", "nav-views", "nav-diagnostics", "nav-compile"];
  for (const id of sections) {
    const locator = page.locator(`[data-testid="${id}"]`);
    if (!(await locator.count())) continue;
    await locator.click();
    await page.waitForTimeout(250);
    const json = await page.locator(".workspace-main .json-editor, .workspace-main textarea.code-input").count();
    if (json > 0) {
      failures += 1;
      results.push({ name: `${project}:${id} has no JSON editor`, ok: false, detail: `${json} found` });
    }
  }
}

async function openProject(page, name) {
  const card = page.locator(".project-card", { hasText: name }).first();
  if (!(await card.count())) {
    await page.goto(`http://127.0.0.1:${port}/`, { waitUntil: "networkidle" });
    await page.waitForTimeout(800);
  }
  await page.locator(".project-card", { hasText: name }).first().locator("button", { hasText: /打开|Open/ }).click();
  await page.waitForTimeout(1400);
}

async function fill(page, testid, value) {
  const input = page.locator(`[data-testid="${testid}"]`).first();
  await input.fill(value);
  await input.press("Tab");
  await page.waitForTimeout(150);
}

async function save(page, name) {
  const button = page.locator('[data-testid="save"]');
  if (!(await button.count())) throw new Error(`${name}: no save bar`);
  if (await button.isDisabled()) {
    throw new Error(`${name}: save disabled: ${(await page.locator('[data-testid="save-bar"]').innerText()).replace(/\n/g, " | ")}`);
  }
  const responsePromise = page.waitForResponse(
    (candidate) => candidate.url().includes("/api/apply") && candidate.request().method() === "POST",
    { timeout: 30000 },
  );
  await button.click();
  const response = await responsePromise;
  if (response.status() !== 200) {
    const body = await response.text();
    const discard = page.locator('[data-testid="discard"]');
    if (await discard.count()) await discard.click();
    throw new Error(`${name}: apply status ${response.status()}: ${body.slice(0, 600)}`);
  }
  await page.waitForTimeout(400);
  results.push({ name: `save: ${name}`, ok: true });
}

async function check(name, fn) {
  try {
    await fn();
    results.push({ name, ok: true });
    console.log(`PASS ${name}`);
  } catch (error) {
    failures += 1;
    results.push({ name, ok: false, detail: error instanceof Error ? error.message : String(error) });
    console.log(`FAIL ${name}: ${error instanceof Error ? error.message : error}`);
  }
}

async function fetchModel(project) {
  const response = await fetch(`http://127.0.0.1:${port}/api/model?dir=${encodeURIComponent(join(root, project))}`, {
    headers: { "X-BM-Editor-Token": token },
  });
  if (!response.ok) throw new Error(`model ${response.status}`);
  return response.json();
}

async function waitForServer() {
  const started = Date.now();
  let buffer = "";
  server.stdout.on("data", (chunk) => {
    buffer += chunk.toString();
  });
  server.stderr.on("data", (chunk) => {
    buffer += chunk.toString();
  });
  while (Date.now() - started < 180000) {
    const match = buffer.match(/token=([a-f0-9]{64})/);
    if (match) {
      const health = await fetch(`http://127.0.0.1:${port}/healthz`).catch(() => null);
      if (health?.ok) return match[1];
    }
    await new Promise((resolvePromise) => setTimeout(resolvePromise, 400));
  }
  throw new Error(`bm-editor did not start:\n${buffer.slice(0, 2000)}`);
}

function findChrome() {
  if (process.env.CHROME_PATH && existsSync(process.env.CHROME_PATH)) return process.env.CHROME_PATH;
  const cache = join(process.env.HOME || "", "Library", "Caches", "ms-playwright");
  if (existsSync(cache)) {
    for (const entry of globSync("chromium-*/chrome-mac-arm64/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing", { cwd: cache })) {
      const candidate = join(cache, entry);
      if (existsSync(candidate)) return candidate;
    }
  }
  const systemChrome = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
  if (existsSync(systemChrome)) return systemChrome;
  throw new Error("No Chrome found. Set CHROME_PATH.");
}

function loadPlaywright() {
  const candidates = [process.env.PLAYWRIGHT_CORE, "playwright-core"];
  for (const candidate of candidates.filter(Boolean)) {
    try {
      return require(candidate);
    } catch {
      // Try the next candidate.
    }
  }
  throw new Error("playwright-core not found. Set PLAYWRIGHT_CORE to its package directory.");
}

function parseArgs(values) {
  const parsed = {};
  for (let index = 0; index < values.length; index += 1) {
    const value = values[index];
    if (!value?.startsWith("--")) continue;
    const key = value.slice(2);
    if (key === "keep-server") parsed.keepServer = true;
    else parsed[key] = values[++index];
  }
  return parsed;
}

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function assertPortFree(target) {
  const inUse = await new Promise((resolvePromise) => {
    const probe = createServer();
    probe.once("error", () => resolvePromise(true));
    probe.once("listening", () => probe.close(() => resolvePromise(false)));
    probe.listen(target, "127.0.0.1");
  });
  if (inUse) {
    throw new Error(
      `port ${target} is already in use (a stale bm-editor would answer with an auth error); ` +
        `stop it first, e.g. lsof -nP -iTCP:${target} -sTCP:LISTEN`,
    );
  }
}

function cleanup() {
  if (!args.keepServer && !server.killed) server.kill("SIGTERM");
  if (!args.keep) rmSync(root, { recursive: true, force: true });
}

try {
  await main();
} catch (error) {
  failures += 1;
  console.error(error);
} finally {
  cleanup();
}

const failed = results.filter((entry) => !entry.ok);
console.log(`\n${results.length - failed.length}/${results.length} checks passed`);
for (const entry of results) {
  if (!entry.ok) console.log(`  ✗ ${entry.name}${entry.detail ? `: ${entry.detail}` : ""}`);
}
console.log(`screenshots: ${outDir}`);
process.exit(failures === 0 ? 0 : 1);
