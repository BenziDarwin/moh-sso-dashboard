import { test, expect } from "@playwright/test";
import { URL } from "node:url";

const admin = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "rbac-admin",
  isAdmin: true,
  isUser: true,
  enabled: true,
  realmRoles: ["admin"],
  clientRoles: {},
  permissions: ["portal:access", "rbac:read", "rbac:write", "systems:read"],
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

const access = {
  user: {
    id: "4f1c2d3e-0000-4000-8000-000000000042",
    username: "jnamuli",
    email: "j.namuli@example.org",
    fullName: "Joan Namuli",
  },
  groups: [],
  realmRoles: ["user"],
  clientRoles: {},
  permissions: [{ key: "portal:access", name: "Portal access" }],
  accessibleSystems: [],
  grantSources: [],
};

// Effective access finds a user by email or username, and says why when it
// can't: no such user, or a user ID that isn't a Keycloak UUID.
test("Effective access looks a user up by email and explains a failed lookup", async ({ page }) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  const lookups = [];
  await page.route("http://127.0.0.1:5417/ssobackend/**", async (route) => {
    const url = new URL(route.request().url());
    const ok = (data) => route.fulfill({ json: { success: true, data } });
    const invalid = (message) =>
      route.fulfill({
        status: 400,
        json: { success: false, error: { code: "INVALID_INPUT", message } },
      });
    if (url.pathname.endsWith("/auth/me")) return ok({ user: admin });
    if (url.pathname.endsWith("/admin/rbac/systems")) return ok([system]);
    if (url.pathname.endsWith("/admin/rbac/systems/alerts"))
      return ok({ ...system, roles: [], accessRoles: [] });
    if (url.pathname.includes("/admin/rbac/effective-access/users/")) {
      const id = decodeURIComponent(url.pathname.split("/").pop());
      lookups.push(`${id}${url.search}`);
      if (url.searchParams.get("email") === "j.namuli@example.org") return ok(access);
      if (id !== "lookup") return invalid("invalid input: invalid userId");
      return invalid("invalid input: user not found");
    }
    if (url.pathname.includes("unread")) return ok({ count: 0 });
    return ok([]);
  });

  await page.goto("/admin/rbac");
  const main = page.locator("#main-content");
  await main.getByRole("button", { name: /Portal-wide/ }).click();
  await main.getByRole("tab", { name: "Effective access", exact: true }).click();

  const mode = main.getByRole("combobox", { name: "Lookup type" });
  const value = main.getByRole("textbox", { name: "User lookup" });
  const explain = main.getByRole("button", { name: "Explain access" });

  await mode.selectOption("email");
  await value.fill("j.namuli@example.org");
  await explain.click();
  await expect(main.getByText("Joan Namuli")).toBeVisible();

  await value.fill("nobody@example.org");
  await explain.click();
  await expect(
    main.getByText("No user has this email address. Check it and try again."),
  ).toBeVisible();

  await mode.selectOption("userId");
  await value.fill("jnamuli");
  await explain.click();
  await expect(
    main.getByText(
      "A user ID is a Keycloak user UUID. To search by name, choose Username or Email.",
    ),
  ).toBeVisible();

  expect(lookups).toEqual([
    "lookup?email=j.namuli%40example.org",
    "lookup?email=nobody%40example.org",
    "jnamuli",
  ]);
  expect(errors).toEqual([]);
});
