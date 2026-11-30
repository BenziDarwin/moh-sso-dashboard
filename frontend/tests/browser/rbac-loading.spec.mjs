import { test, expect } from "@playwright/test";
import { URL } from "node:url";

const user = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "rbac-admin",
  isAdmin: true,
  isUser: true,
  enabled: true,
  realmRoles: ["admin"],
  clientRoles: {},
  permissions: [
    "portal:access",
    "rbac:read",
    "rbac:write",
    "rbac:roles:write",
    "rbac:permissions:write",
    "systems:read",
    "health_contexts:read",
  ],
  systems: [],
  accessibleSystems: [],
  emailVerified: true,
  requirePwdChange: false,
};
const system = {
  clientId: "alerts",
  displayName: "Alerts Manager",
  enabled: true,
  lifecycleStatus: "active",
};
const contexts = Array.from({ length: 6491 }, (_, index) => ({
  id: `context-${index}`,
  code: `GEO-${index}`,
  name: `Facility ${index}`,
  contextType: "FACILITY",
  enabled: true,
  source: "PRIMARY_GEOGRAPHY",
  version: 1,
  parentId: null,
  metadata: {},
}));

test("RBAC defers unused requests and keeps a full geography registry manageable", async ({
  page,
}) => {
  const requests = [];
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  let releasePermissions;
  const permissionGate = new Promise((resolve) => {
    releasePermissions = resolve;
  });
  await page.route("**/*", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (!path.includes("/api/v1/") && !path.includes("/ssobackend/")) return route.continue();
    requests.push(path);
    const ok = (data) => route.fulfill({ json: { success: true, data } });
    if (path.endsWith("/auth/me")) return ok({ user });
    if (path.endsWith("/admin/rbac/systems")) return ok([system]);
    if (path.endsWith("/admin/rbac/systems/alerts"))
      return ok({ ...system, roles: [], accessRoles: [] });
    if (path.endsWith("/admin/rbac/permissions")) {
      await permissionGate;
      return ok([]);
    }
    if (path.endsWith("/admin/health-contexts")) return ok(contexts);
    if (path.endsWith("/admin/health-contexts/drift")) return ok({ items: [], summary: {} });
    if (path.includes("unread")) return ok({ count: 0 });
    return ok([]);
  });
  try {
    await page.goto("/admin/rbac");
    const main = page.locator("#main-content");
    await expect(main.getByRole("heading", { name: "RBAC Management", exact: true })).toBeVisible();
    await expect(
      main.getByRole("combobox", { name: "Selected application", exact: true }),
    ).toHaveValue("Alerts Manager (alerts)");
    expect(requests.some((path) => path.endsWith("/admin/rbac/permissions"))).toBe(false);
    await main.getByRole("button", { name: "Portal-wide", exact: true }).click();
    await expect(main.getByText("Loading permissions...", { exact: true })).toBeVisible();
    // Navigation stays usable while the permissions request remains pending.
    await main.getByRole("tab", { name: "Governance", exact: true }).click();
    await main.getByRole("tab", { name: "Health contexts", exact: true }).click();
    const nodes = main.locator(".health-context-admin__nodes > button");
    await expect(nodes).toHaveCount(50);
    expect(
      requests.some((path) =>
        /role-templates|access-requests|change-requests|seed\/export/.test(path),
      ),
    ).toBe(false);
    await main.getByRole("button", { name: "Next page", exact: true }).click();
    await expect(nodes.first()).toContainText("Facility 50");
    await main.getByRole("searchbox", { name: "Search health contexts" }).fill("Facility 6490");
    await expect(nodes).toHaveCount(1);
    await nodes.first().click();
    const parent = main.getByRole("combobox", { name: "Parent", exact: true });
    await parent.fill("Facility 6489");
    await main.getByRole("option", { name: "Facility 6489 (GEO-6489)", exact: true }).click();
    await expect(parent).toHaveValue("Facility 6489 (GEO-6489)");
    await parent.fill("Facility");
    const menuId = await parent.getAttribute("aria-controls");
    await expect
      .poll(() => page.locator(`[id="${menuId}"]`).getByRole("option").count())
      .toBeLessThanOrEqual(51);
    expect(errors).toEqual([]);
  } finally {
    releasePermissions();
  }
});

for (const width of [1440, 390]) {
  test(`RBAC workspace stays available while applications load and recovers from errors at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    let release;
    const pending = new Promise((resolve) => {
      release = resolve;
    });
    let fail = true;
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.route("**/*", async (route) => {
      const path = new URL(route.request().url()).pathname;
      if (!path.includes("/api/v1/") && !path.includes("/ssobackend/")) return route.continue();
      if (path.endsWith("/auth/me"))
        return route.fulfill({ json: { success: true, data: { user } } });
      if (path.endsWith("/admin/rbac/systems")) {
        await pending;
        if (fail)
          return route.fulfill({
            status: 500,
            json: { success: false, error: { message: "Fixture unavailable" } },
          });
      }
      return route.fulfill({
        json: { success: true, data: path.includes("unread") ? { count: 0 } : [] },
      });
    });
    try {
      await page.goto("/admin/rbac");
      const main = page.locator("#main-content");
      await expect(
        main.getByRole("heading", { name: "RBAC Management", exact: true }),
      ).toBeVisible();
      await expect(main.getByText("Loading applications...", { exact: true })).toBeVisible();
      await main.getByRole("button", { name: "Portal-wide", exact: true }).click();
      await expect(main.getByRole("tab", { name: "Governance", exact: true })).toBeVisible();
      await main.getByRole("button", { name: "This application", exact: true }).click();
      release();
      await expect(main.getByText("Unable to load applications", { exact: true })).toBeVisible();
      await expect(
        main.getByText("No applications are registered yet.", { exact: false }),
      ).toHaveCount(0);
      fail = false;
      await main.getByRole("button", { name: "Retry applications", exact: true }).click();
      await expect(
        main.getByText("No applications are registered yet.", { exact: false }),
      ).toBeVisible();
      await expect(main.getByText("Unable to load applications", { exact: true })).toHaveCount(0);
      await expect(main.locator(".moh-page-shell")).toHaveCount(1);
      expect(errors).toEqual([]);
    } finally {
      release();
    }
  });
}
