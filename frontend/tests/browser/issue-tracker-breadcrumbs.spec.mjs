// An issue opens on its own page, issues/<code>. There is no Back button: the
// breadcrumbs and the browser's back button return to the issue list.
import { test, expect } from "@playwright/test";

import { admin, fixture } from "./shell-extension-fixture.mjs";

const dataStatistics = {
  clientId: "data-statistics",
  displayName: "Data & Statistics",
  roles: [],
  launchUrl: "/apps/dwh",
  systemType: "platform",
  launchMode: "internal",
  displayInLauncher: true,
  displayInSideNav: true,
  navigation: JSON.stringify([
    { id: "issues", label: "Issues", path: "/apps/dwh/issue-tracker/issues" },
  ]),
};
const user = {
  ...admin,
  permissions: [...admin.permissions, "issue_tracker:read"],
  systems: [dataStatistics.clientId],
  accessibleSystems: [dataStatistics],
};

const issue = {
  issue_id: 7,
  issue_code: "HMIS-7",
  program: "HIV",
  dataset: "HMIS 105",
  data_element: "ANC visits",
  org_unit: "Gulu RRH",
  issue: "Totals do not add up",
  date_reported: "2026-12-01",
  reported_by: "slots@example.invalid",
  status: "open",
  issue_type: "Data quality",
  assigned_to: admin.email,
  time_period: "202611",
};

async function issueTracker(page) {
  const { errors } = await fixture(page, { user });
  // API calls only: the page's own URL also ends in /issues.
  await page.route(/\/ssobackend\/.*\/issues(\/HMIS-7)?(\?.*)?$/, (route) =>
    route.fulfill({
      json: { success: true, data: route.request().url().includes("HMIS-7") ? issue : [issue] },
    }),
  );
  return { errors };
}

const breadcrumbs = (page) => page.getByRole("navigation", { name: "Breadcrumb" });

test("an issue has its own page, and the Issues breadcrumb leads back", async ({ page }) => {
  const { errors } = await issueTracker(page);
  await page.goto("/apps/dwh/issue-tracker/issues");
  await page.getByRole("button", { name: "Totals do not add up" }).click();

  await expect(page).toHaveURL(/\/apps\/dwh\/issue-tracker\/issues\/HMIS-7$/);
  await expect(page.getByRole("button", { name: "Back to Issues" })).toHaveCount(0);
  await expect(breadcrumbs(page).getByText("HMIS-7", { exact: true })).toBeVisible();

  await breadcrumbs(page).getByRole("link", { name: "Issues", exact: true }).click();
  await expect(page).toHaveURL(/\/apps\/dwh\/issue-tracker\/issues$/);
  await expect(page.getByRole("button", { name: "Totals do not add up" })).toBeVisible();
  await expect(breadcrumbs(page).getByText("HMIS-7", { exact: true })).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("the browser's back button returns from an issue to the list", async ({ page }) => {
  const { errors } = await issueTracker(page);
  await page.goto("/apps/dwh/issue-tracker/issues");
  await page.getByRole("button", { name: "Totals do not add up" }).click();
  await expect(page).toHaveURL(/\/issues\/HMIS-7$/);

  await page.goBack();
  await expect(page).toHaveURL(/\/apps\/dwh\/issue-tracker\/issues$/);
  await expect(page.getByRole("button", { name: "Totals do not add up" })).toBeVisible();
  expect(errors).toEqual([]);
});

test("a link to an issue opens it directly", async ({ page }) => {
  const { errors } = await issueTracker(page);
  await page.goto("/apps/dwh/issue-tracker/issues/HMIS-7");
  await expect(breadcrumbs(page).getByText("HMIS-7", { exact: true })).toBeVisible();
  await expect(page.getByText("Totals do not add up").first()).toBeVisible();
  expect(errors).toEqual([]);
});
