// Actions on an application and its groups in the RBAC workspace.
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
  permissions: [
    "portal:access",
    "rbac:read",
    "rbac:write",
    "rbac:roles:write",
    "rbac:permissions:write",
    "systems:read",
  ],
  systems: [],
  accessibleSystems: [],
  emailVerified: true,
  requirePwdChange: false,
};

const alerts = {
  clientId: "alerts",
  displayName: "Alerts Manager",
  enabled: true,
  lifecycleStatus: "active",
  systemType: "external",
  launchMode: "new_tab",
  launchUrl: "https://alerts.example.org",
  roles: [],
  accessRoles: [],
};

const API = "http://127.0.0.1:5417/ssobackend/api/v1";

/**
 * Serves the RBAC workspace. `handle` may return a reply for a request, as
 * `{ status, json }`, `{ data }` or `{ status }`; anything else gets the defaults.
 */
async function rbacPage(page, handle = () => undefined) {
  const errors = [];
  const requests = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route(`${API}/**`, async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace("/ssobackend/api/v1", "");
    const ok = (data) => route.fulfill({ json: { success: true, data } });
    if (request.method() !== "GET")
      requests.push({ method: request.method(), path, body: request.postDataJSON() });
    const reply = handle({ request, path });
    if (reply) {
      if ("data" in reply) return ok(reply.data);
      if (reply.json) return route.fulfill({ status: reply.status ?? 200, json: reply.json });
      return route.fulfill({ status: reply.status ?? 204, body: "" });
    }
    if (path === "/auth/me") return ok({ user: admin });
    if (path.includes("unread")) return ok({ count: 0 });
    if (path === "/admin/rbac/systems") return ok([alerts]);
    if (path === "/admin/rbac/systems/alerts") return ok(alerts);
    if (path === "/admin/platform/scopes") return ok([]);
    return ok([]);
  });
  await page.goto("/admin/rbac");
  const main = page.locator("#main-content");
  await expect(main.getByText("Status: Active")).toBeVisible();
  return { errors, requests, main };
}

test("A machine client is removed with a reason; one identity sync uses is refused", async ({
  page,
}) => {
  const identities = [
    {
      applicationId: "alerts",
      clientId: "alerts-platform",
      subject: "sa-1",
      scopes: [],
      enabled: true,
    },
    {
      applicationId: "alerts",
      clientId: "alerts-sync",
      subject: "sa-2",
      scopes: [],
      enabled: true,
    },
  ];
  const base = "/admin/platform/applications/alerts/identities";
  const { errors, requests, main } = await rbacPage(page, ({ request, path }) => {
    if (path === base) return { data: { identities } };
    if (request.method() !== "DELETE") return undefined;
    if (path === `${base}/alerts-sync`)
      return {
        status: 409,
        json: {
          success: false,
          error: {
            code: "IDENTITY_USED_BY_SYNC",
            message:
              "This machine client is the application's identity sync client. Remove identity sync first.",
          },
        },
      };
    if (path === `${base}/alerts-platform`) {
      identities.splice(0, 1);
      return { data: { removed: true } };
    }
    return undefined;
  });

  await main.getByRole("tab", { name: "Machine clients", exact: true }).click();
  const panel = main.getByRole("region", { name: "Machine clients" });
  const rowFor = (client) =>
    panel.getByRole("row").filter({ has: page.getByRole("cell", { name: client }) });

  await rowFor("alerts-sync").getByRole("button", { name: "Remove" }).click();
  let dialog = page.getByRole("dialog", { name: "Remove alerts-sync?" });
  await expect(dialog.getByRole("button", { name: "Remove", exact: true })).toBeDisabled();
  await dialog.getByRole("textbox", { name: "Reason (required)" }).fill("cleanup");
  await dialog.getByRole("button", { name: "Remove", exact: true }).click();
  await expect(panel.getByText("Remove identity sync first.", { exact: false })).toBeVisible();

  await rowFor("alerts-platform").getByRole("button", { name: "Remove" }).click();
  dialog = page.getByRole("dialog", { name: "Remove alerts-platform?" });
  await dialog.getByRole("textbox", { name: "Reason (required)" }).fill("Moved to the new backend");
  await dialog.getByRole("button", { name: "Remove", exact: true }).click();
  await expect(
    panel.getByText("alerts-platform is no longer bound", { exact: false }),
  ).toBeVisible();
  await expect(rowFor("alerts-platform")).toHaveCount(0);

  expect(requests).toEqual([
    { method: "DELETE", path: `${base}/alerts-sync`, body: { reason: "cleanup" } },
    {
      method: "DELETE",
      path: `${base}/alerts-platform`,
      body: { reason: "Moved to the new backend" },
    },
  ]);
  expect(errors).toEqual([]);
});
