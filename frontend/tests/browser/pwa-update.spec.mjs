/* global navigator, process */
import { test, expect } from "@playwright/test";
import { readFileSync, writeFileSync } from "node:fs";
import { URL } from "node:url";

const user = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "portal-user",
  isAdmin: false,
  isUser: true,
  enabled: true,
  realmRoles: ["user"],
  clientRoles: {},
  permissions: ["portal:access"],
  systems: [],
  accessibleSystems: [],
  emailVerified: true,
  requirePwdChange: false,
};

// Let the context's routes see requests that go through the service worker.
process.env.PW_EXPERIMENTAL_SERVICE_WORKER_NETWORK_EVENTS = "1";

const workerFile = new URL("../../dist/sw.js", import.meta.url);
const builtWorker = readFileSync(workerFile, "utf8");

// Put the built worker back whatever the test did.
test.afterEach(() => writeFileSync(workerFile, builtWorker));

// When a new portal version is deployed, the update toast appears once and
// stays until the user acts on it; Refresh activates the new version. It used
// to vanish at once and come back in a loop, without its Refresh button.
test("A new portal version is offered once, stays visible and refreshes", async ({ page }) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));

  await page.context().route("http://127.0.0.1:5417/ssobackend/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    const ok = (data) => route.fulfill({ json: { success: true, data } });
    if (path.endsWith("/auth/me")) return ok({ user });
    if (path.includes("unread")) return ok({ count: 0 });
    return ok([]);
  });

  // A returning visitor: the installed worker controls the page.
  await page.goto("/");
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
  });
  await page.reload();
  await page.waitForFunction(() => Boolean(navigator.serviceWorker.controller));

  const updateToast = page.getByText("A new portal version is available");
  await expect(updateToast).toHaveCount(0);

  // Deploy a new version: the service worker file changes.
  writeFileSync(workerFile, `${builtWorker}\n// next release\n`);
  await page.evaluate(async () => {
    const registration = await navigator.serviceWorker.getRegistration();
    await registration.update();
  });

  await expect(updateToast).toBeVisible();
  // It stays: no auto-close, no blinking, and only one copy.
  for (let check = 0; check < 6; check += 1) {
    await page.waitForTimeout(500);
    await expect(updateToast).toHaveCount(1);
    await expect(updateToast).toBeVisible();
  }

  const refresh = page.getByRole("button", { name: "Refresh", exact: true });
  await expect(refresh).toBeVisible();
  await Promise.all([page.waitForEvent("load"), refresh.click()]);

  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
  });
  const waiting = await page.evaluate(async () =>
    Boolean((await navigator.serviceWorker.getRegistration())?.waiting),
  );
  expect(waiting).toBe(false);
  await page.waitForTimeout(1000);
  await expect(updateToast).toHaveCount(0);
  expect(errors).toEqual([]);
});
