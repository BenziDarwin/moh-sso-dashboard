// The Settings overview's extension slot (`settings.home.sections`), in the staged
// portal: off by default, cards after the portal's own sections at the same width,
// access, failures with retry, the instance cap, navigation and the narrow layout.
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

const SLOT = "settings.home.sections";

const settingsUser = {
  ...admin,
  systems: ["settings"],
  accessibleSystems: [
    {
      clientId: "settings",
      displayName: "Settings",
      launchUrl: "/apps/settings/profile",
      systemType: "platform",
      displayInLauncher: true,
      displayInSideNav: false,
      roles: [],
    },
  ],
};

/** A settings card, built with the overview's own classes. */
const section = (id, title, extra = {}) => ({
  id,
  title,
  className: "cds--tile settings-card",
  text: title,
  ...extra,
});

const overview = (page) => page.getByRole("heading", { name: "Settings overview" });
const sections = (page) => page.getByRole("region", { name: "Module settings" });
const profileCard = (page) =>
  page.locator(".settings-card").filter({ has: page.getByRole("heading", { name: "Profile" }) });

test("module settings are off unless the deployment turns extension slots on", async ({ page }) => {
  const { errors } = await fixture(page, { user: settingsUser });
  await page.goto("/apps/settings");
  await expect(overview(page)).toBeVisible();
  await page.waitForLoadState("networkidle");
  await expect(sections(page)).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("a module's card follows the portal's sections and opens its page", async ({ page }) => {
  const { errors } = await fixture(page, { user: settingsUser, config: enabled });
  await page.goto("/apps/settings");
  await expect(overview(page)).toBeVisible();
  await contribute(page, SLOT, [
    section("slot-test.report-delivery", "Report delivery", { to: "/apps/news" }),
    section("slot-test.audit", "Audit exports", {
      requirements: { requiredPermissions: ["audit:read"] },
    }),
  ]);
  const card = sections(page).getByRole("button", { name: "Report delivery" });
  await expect(card).toBeVisible();
  await expect(sections(page).getByRole("button", { name: "Audit exports" })).toHaveCount(0);
  expect(await slotLoads(page)).toEqual({ "slot-test.report-delivery": 1 });

  // The host gives each card a cell of the same grid as the portal's own cards.
  const profile = await profileCard(page).boundingBox();
  const box = await sections(page).locator("[data-extension-instance]").first().boundingBox();
  expect(box.y).toBeGreaterThan(profile.y);
  expect(Math.abs(box.width - profile.width)).toBeLessThan(2);

  await card.click();
  await expect(page).toHaveURL(/\/apps\/news$/);
  expect(errors).toEqual([]);
});

test("a failed card offers a retry, and the overview shows at most eight", async ({ page }) => {
  const { errors } = await fixture(page, { user: settingsUser, config: enabled });
  await page.goto("/apps/settings");
  await contribute(page, SLOT, [
    section("slot-test.flaky", "Flaky settings", { order: 0, failures: 1 }),
    ...[1, 2, 3, 4, 5, 6, 7, 8].map((n) =>
      section(`slot-test.s${n}`, `Settings ${n}`, { order: n }),
    ),
  ]);
  const retry = sections(page).getByRole("button", { name: "Try again" });
  await expect(retry).toBeVisible();
  await expect(sections(page)).toContainText("This section could not be shown.");
  await expect(sections(page).getByRole("button", { name: "Settings 7" })).toBeVisible();
  expect(await buttonNames(sections(page))).toEqual([
    null,
    "Settings 1",
    "Settings 2",
    "Settings 3",
    "Settings 4",
    "Settings 5",
    "Settings 6",
    "Settings 7",
  ]);
  expect(await slotLoads(page)).not.toHaveProperty("slot-test.s8");

  await retry.click();
  await expect(sections(page).getByRole("button", { name: "Flaky settings" })).toBeVisible();
  expect(errors).toEqual([]);
});

test("the overview holds its layout with a module card at 390px", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 900 });
  const { errors } = await fixture(page, { user: settingsUser, config: enabled });
  await page.goto("/apps/settings");
  await contribute(page, SLOT, [section("slot-test.report-delivery", "Report delivery")]);
  const card = sections(page).getByRole("button", { name: "Report delivery" });
  await expect(card).toBeVisible();
  const box = await card.boundingBox();
  expect(box.x + box.width).toBeLessThanOrEqual(390);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  expect(errors).toEqual([]);
});
