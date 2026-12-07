// The surveillance disease page's extension slot (`surveillance.disease.panels`),
// in the staged portal: panels from other modules in the page's aside, after its
// own resources, that follow the page's disease, week and location through
// slotState and update in place. Covers off by default, access, failures with
// retry and the narrow layout.
/* global document, window */
import { test, expect } from "@playwright/test";
import { URL } from "node:url";

const SLOT = "surveillance.disease.panels";
const REGISTRY_KEY = "@moh-sso/microfrontend/extension-registry";
const base = "/apps/dwh/surveillance";
const week1 = "00000000-0000-0000-0000-000000000001";
const week2 = "00000000-0000-0000-0000-000000000002";

const user = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "panels-reviewer",
  enabled: true,
  emailVerified: true,
  requirePwdChange: false,
  isAdmin: true,
  isUser: true,
  realmRoles: ["admin"],
  clientRoles: {},
  permissions: ["portal:access", "systems:read", "systems:launch", "surveillance:read"],
  systems: ["data-statistics"],
  accessibleSystems: [],
};

async function fixture(page, { config } = {}) {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/ssobackend/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    const data = path.endsWith("/auth/me")
      ? { user }
      : path.endsWith("/notifications/count/unread")
        ? { count: 0 }
        : path.endsWith("/surveillance/weeks")
          ? [
              {
                id: week2,
                epi_year: 2026,
                epi_week: 2,
                week_end_date: "2026-01-11",
                has_reports: true,
              },
              {
                id: week1,
                epi_year: 2026,
                epi_week: 1,
                week_end_date: "2026-01-04",
                has_reports: true,
              },
            ]
          : path.endsWith("/surveillance/diseases")
            ? [{ id: "measles", name: "Measles" }]
            : path.includes("geojson")
              ? { type: "FeatureCollection", features: [] }
              : [];
    await route.fulfill({ json: { success: true, data } });
  });
  if (config) {
    await page.route("**/config.js", async (route) => {
      const response = await route.fetch();
      const body = await response.text();
      await route.fulfill({
        response,
        body: `${body}\nObject.assign(window.__APP_CONFIG__, ${JSON.stringify(config)});`,
      });
    });
  }
  return { errors };
}

/**
 * Registers panels once the page has registered its slot. Each panel shows what it
 * received in slotState, and counts its loads, mounts and updates.
 */
async function contribute(page, panels) {
  await page.waitForFunction(
    ([key, slot]) => globalThis[Symbol.for(key)]?.getSlot(slot),
    [REGISTRY_KEY, SLOT],
  );
  await page.evaluate(
    ([key, slot, list]) => {
      const registry = globalThis[Symbol.for(key)];
      window.panelLog ??= [];
      window.panelLoads ??= {};
      const describe = (title, state) =>
        `${title}: ${state.disease.name} week ${state.epiWeek?.week} district ${state.location.districtId}`;
      for (const { id, title, order, failures = 0, requirements } of list) {
        registry.registerExtension({
          id,
          module: "@moh-sso/slot-test",
          // EXTENSION_API_VERSION
          apiVersion: 1,
          title,
          requirements,
          defaultSlots: [{ slot, order }],
          load: async () => {
            const attempt = (window.panelLoads[id] ?? 0) + 1;
            window.panelLoads[id] = attempt;
            if (attempt <= failures) throw new Error("offline");
            return {
              mount: async ({ domElement, slotState }) => {
                const text = document.createElement("p");
                text.textContent = describe(title, slotState);
                domElement.append(text);
                window.panelLog.push(`mount ${id}`);
              },
              update: async ({ domElement, slotState }) => {
                domElement.querySelector("p").textContent = describe(title, slotState);
                window.panelLog.push(`update ${id}`);
              },
              unmount: async ({ domElement }) => {
                domElement.replaceChildren();
                window.panelLog.push(`unmount ${id}`);
              },
            };
          },
        });
      }
    },
    [REGISTRY_KEY, SLOT, panels],
  );
}

const enabled = { dashboardExtensions: true };
const panels = (page) => page.getByRole("region", { name: "More about Measles" });
const panelLog = (page) => page.evaluate(() => window.panelLog ?? []);
const panelLoads = (page) => page.evaluate(() => window.panelLoads ?? {});
const documentsTile = (page) =>
  page
    .locator(".disease-details-page__tile")
    .filter({ has: page.getByRole("heading", { name: "Relevant documents" }) });

test("the disease page has no module panels unless extension slots are on", async ({ page }) => {
  const { errors } = await fixture(page);
  await page.goto(`${base}/measles?weekId=${week2}`);
  await expect(documentsTile(page)).toBeVisible();
  await page.waitForLoadState("networkidle");
  await expect(panels(page)).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("a panel follows the page's disease, week and location, updating in place", async ({
  page,
}) => {
  const { errors } = await fixture(page, { config: enabled });
  await page.goto(`${base}/measles?weekId=${week2}&regionId=bunyoro&districtId=hoima`);
  await contribute(page, [
    { id: "slot-test.issues", title: "Open issues", order: 1 },
    {
      id: "slot-test.restricted",
      title: "Restricted panel",
      order: 2,
      requirements: { requiredPermissions: ["audit:read"] },
    },
  ]);
  const panel = panels(page).getByText(/^Open issues:/);
  await expect(panel).toHaveText("Open issues: Measles week 2 district hoima");
  await expect(panels(page).getByText(/^Restricted panel/)).toHaveCount(0);
  expect(await panelLoads(page)).toEqual({ "slot-test.issues": 1 });

  // The panel sits in the aside, after the page's own documents.
  const documents = await documentsTile(page).boundingBox();
  const box = await panel.boundingBox();
  expect(box.y).toBeGreaterThan(documents.y);

  const week = page.getByRole("combobox", { name: "Reporting week", exact: true });
  await week.fill("Week 1");
  await page.getByRole("option", { name: "Week 1, 2026" }).click();
  await expect(panel).toHaveText("Open issues: Measles week 1 district hoima");
  const log = await panelLog(page);
  expect(log.filter((entry) => entry.startsWith("mount"))).toEqual(["mount slot-test.issues"]);
  expect(log).toContain("update slot-test.issues");
  expect(log).not.toContain("unmount slot-test.issues");
  expect(errors).toEqual([]);
});

test("a failed panel offers a retry, and its siblings keep working", async ({ page }) => {
  const { errors } = await fixture(page, { config: enabled });
  await page.goto(`${base}/measles?weekId=${week2}`);
  await contribute(page, [
    { id: "slot-test.flaky", title: "Flaky panel", order: 1, failures: 1 },
    { id: "slot-test.steady", title: "Steady panel", order: 2 },
  ]);
  await expect(panels(page).getByText("This panel could not be shown.")).toBeVisible();
  await expect(panels(page).getByText(/^Steady panel: Measles week 2/)).toBeVisible();
  await panels(page).getByRole("button", { name: "Try again" }).click();
  await expect(panels(page).getByText(/^Flaky panel: Measles week 2/)).toBeVisible();
  expect(errors).toEqual([]);
});

test("the page holds its layout with a module panel at 390px", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 900 });
  const { errors } = await fixture(page, { config: enabled });
  await page.goto(`${base}/measles?weekId=${week2}`);
  await contribute(page, [{ id: "slot-test.issues", title: "Open issues" }]);
  const panel = panels(page).locator("[data-extension-instance]");
  await expect(panel).toBeVisible();
  const box = await panel.boundingBox();
  expect(box.x + box.width).toBeLessThanOrEqual(390);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  expect(errors).toEqual([]);
});
