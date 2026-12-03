// The primary navigation bar's extension slot, `shell.header.actions`, in the
// staged portal: off by default, placement in both signed-in headers, access,
// failures with retry, configuration, the instance cap and the narrow layout.
// Extensions are registered in the page's registry from the test, the way a
// module's `extensions` entry registers them.
/* global window, document */
import { test, expect } from "@playwright/test";
import { URL } from "node:url";

const SLOT = "shell.header.actions";
const REGISTRY_KEY = "@moh-sso/microfrontend/extension-registry";

const admin = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "header-admin",
  firstName: "Header",
  lastName: "Reviewer",
  email: "header@example.invalid",
  isAdmin: true,
  isUser: true,
  enabled: true,
  realmRoles: ["admin"],
  clientRoles: {},
  permissions: ["portal:access", "systems:launch"],
  systems: [],
  accessibleSystems: [],
};

/** Serves the portal API, and config.js with `config` applied. */
async function fixture(page, { user = admin, config } = {}) {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/ssobackend/**", async (route) => {
    const url = new URL(route.request().url());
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
  return { errors };
}

/**
 * Registers header actions once the shell has registered its slot. Each action is
 * a plain DOM parcel: a button named by its title that navigates to `to`.
 * `failures` makes the first loads fail.
 */
async function contribute(page, actions) {
  await page.waitForFunction(
    ([key, slot]) => globalThis[Symbol.for(key)]?.getSlot(slot),
    [REGISTRY_KEY, SLOT],
  );
  await page.evaluate(
    ([key, slot, list]) => {
      const registry = globalThis[Symbol.for(key)];
      window.headerLoads ??= {};
      for (const { id, title, order, to = "/apps/news", failures = 0, requirements } of list) {
        registry.registerExtension({
          id,
          module: "@moh-sso/header-test",
          // EXTENSION_API_VERSION
          apiVersion: 1,
          title,
          requirements,
          defaultSlots: [{ slot, order }],
          load: async () => {
            const attempt = (window.headerLoads[id] ?? 0) + 1;
            window.headerLoads[id] = attempt;
            if (attempt <= failures) throw new Error("offline");
            return {
              mount: async ({ domElement, navigate }) => {
                const button = document.createElement("button");
                button.type = "button";
                button.className = "cds--header__action";
                button.setAttribute("aria-label", title);
                button.textContent = title.slice(0, 1);
                button.addEventListener("click", () => navigate?.(to));
                domElement.append(button);
              },
              unmount: async ({ domElement }) => domElement.replaceChildren(),
            };
          },
        });
      }
    },
    [REGISTRY_KEY, SLOT, actions],
  );
}

const enabled = { dashboardExtensions: true };
const banner = (page) => page.getByRole("banner");
const slot = (page) => banner(page).getByRole("region", { name: "Module actions" });
const headerLoads = (page) => page.evaluate(() => window.headerLoads ?? {});
const actionNames = (page) =>
  slot(page)
    .getByRole("button")
    .evaluateAll((buttons) => buttons.map((button) => button.getAttribute("aria-label")));

test("the header slot is off unless the deployment turns extension slots on", async ({ page }) => {
  const { errors } = await fixture(page);
  await page.goto("/admin/home");
  await expect(page.getByRole("heading", { name: "Admin Overview", exact: true })).toBeVisible();
  await page.waitForLoadState("networkidle");
  await expect(slot(page)).toHaveCount(0);
  await expect(banner(page).getByRole("button", { name: "Logout" })).toBeVisible();
  expect(errors).toEqual([]);
});

test("a contributed action sits before the portal's own actions in both headers", async ({
  page,
}) => {
  const { errors } = await fixture(page, { config: enabled });
  await page.goto("/admin/home");
  await contribute(page, [{ id: "header-test.help", title: "Help desk", to: "/apps/news" }]);

  const action = slot(page).getByRole("button", { name: "Help desk" });
  await expect(action).toBeVisible();
  const actionBox = await action.boundingBox();
  const logoutBox = await banner(page).getByRole("button", { name: "Logout" }).boundingBox();
  expect(actionBox.x).toBeLessThan(logoutBox.x);
  // The bar keeps its height.
  expect(actionBox.height).toBeLessThanOrEqual(48);

  // The action navigates through the portal's router into the user layout, whose
  // header shows the same action once.
  await action.click();
  await expect(page).toHaveURL(/\/apps\/news$/);
  await expect(slot(page).getByRole("button", { name: "Help desk" })).toHaveCount(1);
  expect(await headerLoads(page)).toEqual({ "header-test.help": 1 });
  expect(errors).toEqual([]);
});

test("an action the user may not see is neither shown nor loaded", async ({ page }) => {
  const { errors } = await fixture(page, { config: enabled });
  await page.goto("/admin/home");
  await contribute(page, [
    { id: "header-test.open", title: "Open action", order: 1 },
    {
      id: "header-test.audit",
      title: "Audit action",
      order: 2,
      requirements: { requiredPermissions: ["audit:read"] },
    },
  ]);
  await expect(slot(page).getByRole("button", { name: "Open action" })).toBeVisible();
  await expect(slot(page).getByRole("button", { name: "Audit action" })).toHaveCount(0);
  expect(await headerLoads(page)).toEqual({ "header-test.open": 1 });
  expect(errors).toEqual([]);
});

test("an action that fails to load shows a compact retry, and siblings keep working", async ({
  page,
}) => {
  const { errors } = await fixture(page, { config: enabled });
  await page.goto("/admin/home");
  await contribute(page, [
    { id: "header-test.flaky", title: "Flaky action", order: 1, failures: 1 },
    { id: "header-test.steady", title: "Steady action", order: 2 },
  ]);
  const retry = slot(page).getByRole("button", {
    name: "Flaky action could not be shown. Try again",
  });
  await expect(retry).toBeVisible();
  await expect(slot(page).getByRole("button", { name: "Steady action" })).toBeVisible();
  // No error paragraph or loading line spills into the bar: only the icon button.
  await expect(slot(page).locator("p")).toHaveCount(0);

  await retry.click();
  await expect(slot(page).getByRole("button", { name: "Flaky action" })).toBeVisible();
  await expect(retry).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("configuration can hide and reorder actions", async ({ page }) => {
  const { errors } = await fixture(page, {
    config: {
      ...enabled,
      extensionSlots: {
        [SLOT]: { remove: ["header-test.hidden"], order: { "header-test.second": 0 } },
      },
    },
  });
  await page.goto("/admin/home");
  await contribute(page, [
    { id: "header-test.first", title: "First action", order: 1 },
    { id: "header-test.second", title: "Second action", order: 2 },
    { id: "header-test.hidden", title: "Hidden action", order: 3 },
  ]);
  await expect(slot(page).getByRole("button", { name: "First action" })).toBeVisible();
  await expect(slot(page).getByRole("button", { name: "Second action" })).toBeVisible();
  expect(await actionNames(page)).toEqual(["Second action", "First action"]);
  expect(Object.keys(await headerLoads(page)).sort()).toEqual([
    "header-test.first",
    "header-test.second",
  ]);
  expect(errors).toEqual([]);
});

test("the bar shows at most four contributed actions", async ({ page }) => {
  const { errors } = await fixture(page, { config: enabled });
  await page.goto("/admin/home");
  await contribute(
    page,
    [1, 2, 3, 4, 5].map((n) => ({ id: `header-test.a${n}`, title: `Action ${n}`, order: n })),
  );
  await expect(slot(page).getByRole("button", { name: "Action 4" })).toBeVisible();
  expect(await actionNames(page)).toEqual(["Action 1", "Action 2", "Action 3", "Action 4"]);
  expect(await headerLoads(page)).not.toHaveProperty("header-test.a5");
  expect(errors).toEqual([]);
});

for (const width of [390, 1440]) {
  test(`the header holds its layout with a contributed action at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const { errors } = await fixture(page, { config: enabled });
    await page.goto("/admin/home");
    await contribute(page, [{ id: "header-test.help", title: "Help desk" }]);
    await expect(slot(page).getByRole("button", { name: "Help desk" })).toBeVisible();

    const logout = await banner(page).getByRole("button", { name: "Logout" }).boundingBox();
    expect(logout.x + logout.width).toBeLessThanOrEqual(width);
    const headerBox = await banner(page).boundingBox();
    expect(headerBox.height).toBeLessThanOrEqual(48);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
    expect(errors).toEqual([]);
  });
}
