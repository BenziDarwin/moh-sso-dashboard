/* global window */
// The extension runtime in the staged portal: every published extension entry
// meets the contract, the shell and the remotes share one registry, one React and
// one store, a widget is cleaned up when its route is left, failed loads stay
// contained, the layout holds at narrow and wide sizes, and the local (hybrid)
// pilot runtime works as the production remote runtime does.
import { readFileSync } from "node:fs";
import { URL } from "node:url";
import { test, expect } from "@playwright/test";

const { imports } = JSON.parse(
  readFileSync(new URL("../../dist/import-map.json", import.meta.url)),
);
const extensionEntries = Object.keys(imports).filter((name) =>
  /^@moh-sso\/[^/]+\/extensions$/.test(name),
);
const REGISTRY_KEY = "@moh-sso/microfrontend/extension-registry";
const SUMMARY = "report-scheduler.scheduled-reports-summary";

const admin = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "runtime-admin",
  firstName: "Runtime",
  lastName: "Reviewer",
  email: "runtime@example.invalid",
  isAdmin: true,
  isUser: true,
  enabled: true,
  realmRoles: ["admin"],
  clientRoles: {},
  permissions: ["portal:access", "systems:launch", "report_scheduler:read"],
  systems: ["data-statistics"],
  accessibleSystems: [
    {
      clientId: "data-statistics",
      displayName: "Data & Statistics",
      launchUrl: "/apps/dwh/report-scheduler",
      systemType: "platform",
      displayInLauncher: true,
      displayInSideNav: false,
      roles: [],
    },
  ],
};

const schedules = ["Malaria weekly", "Stock-outs"].map((reportName, index) => ({
  id: `schedule-${index}`,
  healthBiReportId: `report-${index}`,
  reportName,
  frequency: "weekly",
  timezone: "Africa/Kampala",
  periodStrategy: "previous_week",
  parameters: {},
  outputFormat: "pdf",
  outputConfig: {},
  timing: { timeOfDay: "08:00" },
  healthContext: {},
  recipients: [],
  enabled: true,
  createdBy: "fixture",
  createdAt: "2026-11-01T08:00:00Z",
  updatedAt: "2026-11-01T08:00:00Z",
  nextRunAt: `2026-12-0${index + 4}T05:00:00Z`,
}));

/** Counts React DOM renderers: each copy of React DOM on the page injects one. */
function installRendererCounter() {
  const renderers = new Map();
  globalThis.__REACT_DEVTOOLS_GLOBAL_HOOK__ = {
    renderers,
    supportsFiber: true,
    isDisabled: false,
    inject(renderer) {
      const id = renderers.size + 1;
      renderers.set(id, renderer);
      return id;
    },
    checkDCE() {},
    onScheduleFiberRoot() {},
    onCommitFiberRoot() {},
    onCommitFiberUnmount() {},
    onPostCommitFiberRoot() {},
  };
}

async function fixture(page, config = {}) {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.addInitScript(installRendererCounter);
  await page.route("**/ssobackend/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    const data = path.endsWith("/auth/me")
      ? { user: admin }
      : path.endsWith("/report-scheduler/schedules")
        ? schedules
        : path.endsWith("/report-scheduler")
          ? { name: "Report Scheduler", enabled: true }
          : [];
    await route.fulfill({ json: { success: true, data } });
  });
  await page.route("**/config.js", async (route) => {
    const response = await route.fetch();
    const settings = { dashboardExtensions: true, ...config };
    await route.fulfill({
      response,
      body: `${await response.text()}\nObject.assign(window.__APP_CONFIG__, ${JSON.stringify(settings)});`,
    });
  });
  return errors;
}

const widget = (page) =>
  page.getByRole("region", { name: "Dashboard widgets" }).getByRole("region", {
    name: "Scheduled reports",
  });

test("every published extension entry meets the contract and loads a parcel", async ({ page }) => {
  expect(extensionEntries.length).toBeGreaterThan(0);
  await page.route("**/__extension-entries.html", (route) =>
    route.fulfill({
      contentType: "text/html",
      body: `<!doctype html><script>globalThis.process={env:{NODE_ENV:"production"}};</script><script type="importmap">${JSON.stringify({ imports })}</script>`,
    }),
  );
  await page.goto("/__extension-entries.html");
  const results = await page.evaluate(async (entries) => {
    const mf = await import("@moh-sso/microfrontend");
    const report = [];
    for (const entry of entries) {
      const { extensions } = await import(entry);
      const registry = mf.createExtensionRegistry();
      for (const definition of extensions) {
        for (const { slot } of definition.defaultSlots ?? []) {
          if (!registry.getSlot(slot))
            registry.registerSlot({ name: slot, owner: "@moh-sso/test" });
        }
        const accepted = registry.registerExtension(definition);
        const parcel = accepted ? await registry.loadExtension(definition.id) : undefined;
        report.push({
          entry,
          id: definition.id,
          accepted,
          apiVersion: definition.apiVersion === mf.EXTENSION_API_VERSION,
          lifecycle: typeof parcel?.mount === "function" && typeof parcel?.unmount === "function",
          diagnostics: registry.getDiagnostics().map((diagnostic) => diagnostic.code),
        });
      }
    }
    return report;
  }, extensionEntries);
  expect(results.length).toBeGreaterThan(0);
  for (const result of results) {
    expect(result, result.id).toMatchObject({
      accepted: true,
      apiVersion: true,
      lifecycle: true,
      diagnostics: [],
    });
  }
});

test("the shell and the remotes share one registry, one React and one store", async ({ page }) => {
  const errors = await fixture(page);
  await page.goto("/admin/home");
  await expect(widget(page)).toContainText("2 active schedules");

  const runtime = await page.evaluate(async (key) => {
    const mf = await import("@moh-sso/microfrontend");
    const { store } = await import("@moh-sso/state");
    const pageRegistry = globalThis[Symbol.for(key)];
    const queries = Object.keys(store.getState().api?.queries ?? {});
    return {
      sameRegistry: Boolean(pageRegistry) && mf.getExtensionRegistry() === pageRegistry,
      slotRegisteredByShell: Boolean(pageRegistry?.getSlot("admin.home.widgets")),
      extensionFromRemote: Boolean(
        pageRegistry?.getExtension("report-scheduler.scheduled-reports-summary"),
      ),
      reactRenderers: globalThis.__REACT_DEVTOOLS_GLOBAL_HOOK__.renderers.size,
      signedInUser: store.getState().auth?.user?.username,
      widgetQueryInSharedStore: queries.some((query) => query.startsWith("getReportSchedules(")),
    };
  }, REGISTRY_KEY);
  expect(runtime).toEqual({
    sameRegistry: true,
    slotRegisteredByShell: true,
    extensionFromRemote: true,
    reactRenderers: 1,
    signedInUser: "runtime-admin",
    widgetQueryInSharedStore: true,
  });
  expect(errors).toEqual([]);
});

test("leaving the page unmounts the widget, and returning mounts one again", async ({ page }) => {
  const errors = await fixture(page);
  await page.goto("/admin/home");
  await expect(widget(page)).toContainText("2 active schedules");

  await widget(page).getByRole("button", { name: "Open Report Scheduler" }).click();
  await expect(page).toHaveURL(/\/apps\/dwh\/report-scheduler$/);
  // The route-based app still mounts next to the extension runtime.
  await expect(page.getByRole("heading", { name: "Report Scheduler", exact: true })).toBeVisible();
  await expect(page.locator("[data-extension-slot], [data-extension-parcel]")).toHaveCount(0);
  await expect(page.locator(".moh-scheduled-reports-summary")).toHaveCount(0);

  await page.goBack();
  await expect(widget(page)).toContainText("2 active schedules");
  await expect(page.locator("[data-extension-instance]")).toHaveCount(1);
  await expect(page.locator(".moh-scheduled-reports-summary")).toHaveCount(1);
  expect(errors).toEqual([]);
});

test("a widget whose code fails to load shows its own error and recovers on retry", async ({
  page,
}) => {
  const errors = await fixture(page);
  let blocked = true;
  await page.route("**/mf/report-scheduler/assets/scheduled-reports-summary-*.js", (route) =>
    blocked ? route.abort() : route.continue(),
  );
  await page.goto("/admin/home");
  const item = page.locator(`[data-extension-instance="${SUMMARY}"]`);
  await expect(item).toHaveAttribute("data-extension-state", "failed");
  await expect(item.getByRole("alert")).toContainText("Scheduled reports could not be shown.");
  await expect(page.getByRole("heading", { name: "Admin Overview", exact: true })).toBeVisible();

  blocked = false;
  await item.getByRole("button", { name: "Try again" }).click();
  await expect(widget(page)).toContainText("2 active schedules");
  expect(errors).toEqual([]);
});

test("a contributor whose extensions entry fails to load leaves the page as it was", async ({
  page,
}) => {
  const errors = await fixture(page);
  const warnings = [];
  page.on("console", (message) => {
    if (message.type() === "warning") warnings.push(message.text());
  });
  // The import map versions stable entries (extensions.js?v=<hash>).
  await page.route(/\/mf\/report-scheduler\/extensions\.js(?:\?.*)?$/, (route) => route.abort());
  await page.goto("/admin/home");
  await expect(page.getByRole("heading", { name: "Admin Overview", exact: true })).toBeVisible();
  await expect.poll(() => warnings.some((text) => text.includes("could not be loaded"))).toBe(true);
  await expect(page.getByRole("region", { name: "Dashboard widgets" })).toHaveCount(0);
  expect(errors).toEqual([]);
});

for (const [width, minColumns] of [
  [390, 1],
  [1440, 2],
]) {
  test(`the widget fits the Admin Overview at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await fixture(page);
    await page.goto("/admin/home");
    await expect(widget(page)).toContainText("2 active schedules");
    const slot = page.getByRole("region", { name: "Dashboard widgets" });
    const columns = await slot.evaluate(
      (node) => window.getComputedStyle(node).gridTemplateColumns.split(" ").length,
    );
    expect(columns).toBeGreaterThanOrEqual(minColumns);
    if (width < 600) expect(columns).toBe(1);
    const main = page.locator("#main-content");
    expect(await main.evaluate((node) => node.scrollWidth <= node.clientWidth)).toBe(true);
    const card = await widget(page).boundingBox();
    expect(card.x).toBeGreaterThanOrEqual(0);
    expect(card.x + card.width).toBeLessThanOrEqual(width);
  });
}

test("the local hybrid runtime renders the widget and still mounts route-based apps", async ({
  page,
}) => {
  const errors = await fixture(page, {
    microfrontendMode: "local",
    singleSpaOrchestration: false,
    microfrontendMountMode: "hybrid",
  });
  await page.goto("/admin/home");
  await expect(widget(page)).toContainText("2 active schedules");
  expect(await page.evaluate(() => globalThis.__REACT_DEVTOOLS_GLOBAL_HOOK__.renderers.size)).toBe(
    1,
  );
  await widget(page).getByRole("button", { name: "Open Report Scheduler" }).click();
  await expect(page.getByRole("heading", { name: "Report Scheduler", exact: true })).toBeVisible();
  await expect(page.locator("[data-extension-parcel]")).toHaveCount(0);
  expect(errors).toEqual([]);
});
