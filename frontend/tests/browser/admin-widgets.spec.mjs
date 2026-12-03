// The Report Scheduler summary widget in the Admin Overview's extension slot, in
// the staged portal: off by default, access, loading, empty and error states,
// navigation, and configuration-driven hide, reorder and per-instance settings.
import { test, expect } from "@playwright/test";
import { URL } from "node:url";

const admin = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "widgets-admin",
  firstName: "Widget",
  lastName: "Reviewer",
  email: "widgets@example.invalid",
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

const schedule = (id, reportName, nextRunAt, enabled = true) => ({
  id,
  healthBiReportId: `report-${id}`,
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
  enabled,
  createdBy: "fixture",
  createdAt: "2026-11-01T08:00:00Z",
  updatedAt: "2026-11-01T08:00:00Z",
  nextRunAt,
});

const schedules = [
  schedule("c", "Malaria weekly", "2026-12-09T05:00:00Z"),
  schedule("a", "Immunisation coverage", "2026-12-04T05:00:00Z"),
  schedule("b", "Stock-outs", "2026-12-05T05:00:00Z"),
  schedule("d", "Paused report", undefined, false),
];

/**
 * Serves the portal API and config.js. `respond(url)` answers schedule requests:
 * return `{ status, data }`, or a promise to hold the response.
 */
async function fixture(page, { user = admin, config, respond } = {}) {
  const errors = [];
  const requests = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/ssobackend/**", async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname.endsWith("/report-scheduler/schedules")) {
      requests.push(url.search);
      const { status = 200, data } = await (respond?.(url) ?? {
        data:
          url.searchParams.get("enabled") === "true"
            ? schedules.filter((s) => s.enabled)
            : schedules,
      });
      await route.fulfill({
        status,
        json: status === 200 ? { success: true, data } : { success: false, error: "fixture" },
      });
      return;
    }
    const data = url.pathname.endsWith("/auth/me") ? { user } : [];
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
  return { errors, requests };
}

const enabled = { dashboardExtensions: true };
const widgets = (page) => page.getByRole("region", { name: "Dashboard widgets" });
const widget = (page) => widgets(page).getByRole("region", { name: "Scheduled reports" });

test("widgets are off unless the deployment turns them on", async ({ page }) => {
  const { errors, requests } = await fixture(page);
  await page.goto("/admin/home");
  await expect(page.getByRole("heading", { name: "Admin Overview", exact: true })).toBeVisible();
  await page.waitForLoadState("networkidle");
  await expect(widgets(page)).toHaveCount(0);
  expect(requests).toEqual([]);
  expect(errors).toEqual([]);
});

test("an allowed user sees active schedules and the next runs, and can open the scheduler", async ({
  page,
}) => {
  const { errors, requests } = await fixture(page, { config: enabled });
  await page.goto("/admin/home");
  const card = widget(page);
  await expect(card.getByRole("heading", { name: "Scheduled reports" })).toBeVisible();
  await expect(card).toContainText("3 active schedules");
  await expect(card.getByRole("list", { name: "Next runs" }).getByRole("listitem")).toHaveText([
    /Immunisation coverage/,
    /Stock-outs/,
    /Malaria weekly/,
  ]);
  expect(requests).toEqual(["?limit=100&enabled=true"]);

  // The widget sits after Quick actions, inside the page, not in a second layout.
  await expect(page.locator(".moh-page-shell")).toHaveCount(1);
  await card.getByRole("button", { name: "Open Report Scheduler" }).click();
  await expect(page).toHaveURL(/\/apps\/dwh\/report-scheduler$/);
  expect(errors).toEqual([]);
});

test("a user without report_scheduler:read gets no widget and no request", async ({ page }) => {
  const { errors, requests } = await fixture(page, {
    config: enabled,
    user: { ...admin, permissions: ["portal:access", "systems:launch"] },
  });
  await page.goto("/admin/home");
  await expect(page.getByRole("heading", { name: "Admin Overview", exact: true })).toBeVisible();
  await page.waitForLoadState("networkidle");
  await expect(widgets(page)).toHaveCount(0);
  expect(requests).toEqual([]);
  expect(errors).toEqual([]);
});

test("loading, empty and error states, with retry", async ({ page }) => {
  let release;
  let calls = 0;
  const { errors } = await fixture(page, {
    config: enabled,
    respond: () => {
      calls += 1;
      if (calls === 1) return new Promise((resolve) => (release = () => resolve({ data: [] })));
      if (calls === 2) return { status: 500 };
      return { data: schedules.filter((s) => s.enabled) };
    },
  });
  await page.goto("/admin/home");
  const card = widget(page);
  // Exact: the slot's own "Loading Scheduled reports…" can still be showing while the widget mounts.
  await expect(card.getByText("Loading scheduled reports…", { exact: true })).toBeVisible();
  await expect.poll(() => typeof release).toBe("function");
  release();
  await expect(card).toContainText("No active scheduled reports.");

  // A fresh visit fails, then recovers on retry; the rest of the page is unaffected.
  await page.reload();
  await expect(widget(page)).toContainText("Scheduled reports could not be loaded.");
  await expect(page.getByRole("heading", { name: "Admin Overview", exact: true })).toBeVisible();
  await widget(page).getByRole("button", { name: "Try again" }).click();
  await expect(widget(page)).toContainText("3 active schedules");
  expect(errors).toEqual([]);
});

test("a forbidden response says so and offers no retry", async ({ page }) => {
  const { errors } = await fixture(page, { config: enabled, respond: () => ({ status: 403 }) });
  await page.goto("/admin/home");
  await expect(widget(page)).toContainText("You don't have access to scheduled reports.");
  await expect(widget(page).getByRole("button", { name: "Try again" })).toHaveCount(0);
  expect(errors).toEqual([]);
});

const SUMMARY = "report-scheduler.scheduled-reports-summary";

test("configuration can hide the widget", async ({ page }) => {
  const { errors, requests } = await fixture(page, {
    config: { ...enabled, extensionSlots: { "admin.home.widgets": { remove: [SUMMARY] } } },
  });
  await page.goto("/admin/home");
  await expect(page.getByRole("heading", { name: "Admin Overview", exact: true })).toBeVisible();
  await page.waitForLoadState("networkidle");
  await expect(widgets(page)).toHaveCount(0);
  expect(requests).toEqual([]);
  expect(errors).toEqual([]);
});

test("configuration adds an instance with its own order and settings", async ({ page }) => {
  const { errors } = await fixture(page, {
    config: {
      ...enabled,
      extensionSlots: {
        "admin.home.widgets": {
          configure: { [SUMMARY]: { limit: 1 } },
          add: [{ extension: SUMMARY, key: "all", order: 0, settings: { enabledOnly: false } }],
        },
      },
    },
  });
  await page.goto("/admin/home");
  const items = widgets(page).locator("[data-extension-instance]");
  await expect(items).toHaveCount(2);
  await expect(items.nth(0)).toHaveAttribute("data-extension-instance", `${SUMMARY}:all`);
  await expect(items.nth(0)).toContainText("4 schedules");
  await expect(items.nth(0).getByRole("listitem")).toHaveCount(3);
  await expect(items.nth(1)).toHaveAttribute("data-extension-instance", SUMMARY);
  await expect(items.nth(1)).toContainText("3 active schedules");
  await expect(items.nth(1).getByRole("listitem")).toHaveCount(1);
  expect(errors).toEqual([]);
});
