// The Admin Overview's quick-actions slot (`admin.home.quick-actions`) and the
// account panel's links slot (`shell.account.links`), in the staged portal: off by
// default, placement after the portal's own entries, access, failures with retry,
// the instance cap, navigation and the narrow layout.
/* global document */
import { test, expect } from "@playwright/test";

import {
  admin,
  buttonNames,
  contribute,
  enabled,
  fixture,
  slotLoads,
} from "./shell-extension-fixture.mjs";

const QUICK_ACTIONS = "admin.home.quick-actions";
const ACCOUNT_LINKS = "shell.account.links";

/** A quick-action card, styled with the shell's own classes. */
const card = (id, title, extra = {}) => ({
  id,
  title,
  className: "quick-action",
  text: title,
  ...extra,
});
/** An account link, styled like the panel's own Carbon buttons. */
const link = (id, title, extra = {}) => ({
  id,
  title,
  className: "cds--btn cds--btn--tertiary",
  text: title,
  ...extra,
});

const quickActions = (page) => page.getByRole("region", { name: "More quick actions" });
const quickHeading = (page) => page.getByRole("heading", { name: "Quick actions" });
const overview = (page) => page.getByRole("heading", { name: "Admin Overview", exact: true });

const openAccount = async (page) => {
  await page.getByRole("button", { name: `Signed in as ${admin.username}` }).click();
  const panel = page.getByRole("region", { name: "Your account" });
  await expect(panel).toBeVisible();
  return panel;
};
const accountLinks = (page) => page.getByRole("region", { name: "More links" });

test.describe("quick actions", () => {
  test("are off unless the deployment turns extension slots on", async ({ page }) => {
    const { errors } = await fixture(page, {
      user: { ...admin, permissions: [...admin.permissions, "users:read"] },
    });
    await page.goto("/admin/home");
    await expect(page.getByRole("button", { name: "Manage users" })).toBeVisible();
    await page.waitForLoadState("networkidle");
    await expect(quickActions(page)).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test("a contribution shows the section even when the user has no built-in actions", async ({
    page,
  }) => {
    const { errors } = await fixture(page, { config: enabled });
    await page.goto("/admin/home");
    await expect(overview(page)).toBeVisible();
    await expect(quickHeading(page)).toHaveCount(0);

    await contribute(page, QUICK_ACTIONS, [
      card("slot-test.upload", "Upload weekly data", { to: "/apps/news" }),
    ]);
    await expect(quickHeading(page)).toBeVisible();
    const action = quickActions(page).getByRole("button", { name: "Upload weekly data" });
    await expect(action).toBeVisible();
    await action.click();
    await expect(page).toHaveURL(/\/apps\/news$/);
    expect(errors).toEqual([]);
  });

  test("contributed cards follow the built-in ones, filtered by access", async ({ page }) => {
    const { errors } = await fixture(page, {
      config: enabled,
      user: { ...admin, permissions: [...admin.permissions, "users:read"] },
    });
    await page.goto("/admin/home");
    await contribute(page, QUICK_ACTIONS, [
      card("slot-test.open", "Open task", { order: 1 }),
      card("slot-test.audit", "Audit task", {
        order: 2,
        requirements: { requiredPermissions: ["audit:read"] },
      }),
    ]);
    const contributed = quickActions(page).getByRole("button", { name: "Open task" });
    await expect(contributed).toBeVisible();
    await expect(quickActions(page).getByRole("button", { name: "Audit task" })).toHaveCount(0);
    expect(await slotLoads(page)).toEqual({ "slot-test.open": 1 });

    const builtIn = await page.getByRole("button", { name: "Manage users" }).boundingBox();
    const box = await contributed.boundingBox();
    expect(box.y).toBeGreaterThan(builtIn.y);
    // The card takes the grid cell's width, like the built-in cards.
    expect(Math.abs(box.width - builtIn.width)).toBeLessThan(2);
    expect(errors).toEqual([]);
  });

  test("a failed card offers a retry, and the slot shows at most six", async ({ page }) => {
    const { errors } = await fixture(page, { config: enabled });
    await page.goto("/admin/home");
    await contribute(page, QUICK_ACTIONS, [
      card("slot-test.flaky", "Flaky task", { order: 0, failures: 1 }),
      ...[1, 2, 3, 4, 5, 6].map((n) => card(`slot-test.t${n}`, `Task ${n}`, { order: n })),
    ]);
    const retry = quickActions(page).getByRole("button", {
      name: "Flaky task could not be shown",
    });
    await expect(retry).toBeVisible();
    await expect(quickActions(page).getByRole("button", { name: "Task 5" })).toBeVisible();
    expect(await buttonNames(quickActions(page))).toEqual([
      "Flaky task could not be shown",
      "Task 1",
      "Task 2",
      "Task 3",
      "Task 4",
      "Task 5",
    ]);
    expect(await slotLoads(page)).not.toHaveProperty("slot-test.t6");

    await retry.click();
    await expect(quickActions(page).getByRole("button", { name: "Flaky task" })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test("the section holds its layout at 390px", async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 900 });
    const { errors } = await fixture(page, { config: enabled });
    await page.goto("/admin/home");
    await contribute(page, QUICK_ACTIONS, [card("slot-test.upload", "Upload weekly data")]);
    const action = quickActions(page).getByRole("button", { name: "Upload weekly data" });
    await expect(action).toBeVisible();
    const box = await action.boundingBox();
    expect(box.x + box.width).toBeLessThanOrEqual(390);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      390,
    );
    expect(errors).toEqual([]);
  });
});

test.describe("account links", () => {
  test("are off unless the deployment turns extension slots on", async ({ page }) => {
    const { errors } = await fixture(page);
    await page.goto("/admin/home");
    const panel = await openAccount(page);
    await expect(panel.getByRole("button", { name: "Sign out" })).toBeVisible();
    await expect(accountLinks(page)).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test("a contributed link sits after the portal's links, and navigating closes the panel", async ({
    page,
  }) => {
    const { errors } = await fixture(page, { config: enabled });
    await page.goto("/admin/home");
    await contribute(page, ACCOUNT_LINKS, [
      link("slot-test.my-reports", "My scheduled reports", { to: "/apps/news" }),
    ]);
    const panel = await openAccount(page);
    const contributed = accountLinks(page).getByRole("button", { name: "My scheduled reports" });
    await expect(contributed).toBeVisible();

    // Measured together, and again until the panel has finished sliding in.
    await expect(async () => {
      const administration = await panel
        .getByRole("button", { name: "Administration" })
        .boundingBox();
      const signOut = await panel.getByRole("button", { name: "Sign out" }).boundingBox();
      const box = await contributed.boundingBox();
      expect(box.y).toBeGreaterThan(administration.y);
      expect(box.y).toBeLessThan(signOut.y);
      expect(Math.abs(box.x - administration.x)).toBeLessThan(2);
      expect(Math.abs(box.width - administration.width)).toBeLessThan(2);
    }).toPass();

    await contributed.click();
    await expect(page).toHaveURL(/\/apps\/news$/);
    await expect(page.getByRole("region", { name: "Your account" })).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test("a failed link offers a retry in the user layout's panel too", async ({ page }) => {
    const { errors } = await fixture(page, { config: enabled });
    await page.goto("/apps/news");
    await contribute(page, ACCOUNT_LINKS, [link("slot-test.flaky", "Flaky link", { failures: 1 })]);
    await openAccount(page);
    const retry = accountLinks(page).getByRole("button", {
      name: "Flaky link could not be shown. Try again",
    });
    await expect(retry).toBeVisible();
    await retry.click();
    await expect(accountLinks(page).getByRole("button", { name: "Flaky link" })).toBeVisible();
    expect(errors).toEqual([]);
  });
});
