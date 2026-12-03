// Shared by the shell slot specs: serves the portal API and config.js, and
// registers test extensions in the page's registry, the way a module's
// `extensions` entry registers them.
/* global window, document */
import { URL } from "node:url";

const REGISTRY_KEY = "@moh-sso/microfrontend/extension-registry";

export const admin = {
  id: "00000000-0000-0000-0000-000000000001",
  username: "slot-admin",
  firstName: "Slot",
  lastName: "Reviewer",
  email: "slots@example.invalid",
  isAdmin: true,
  isUser: true,
  enabled: true,
  realmRoles: ["admin"],
  clientRoles: {},
  permissions: ["portal:access", "systems:launch"],
  systems: [],
  accessibleSystems: [],
};

export const enabled = { dashboardExtensions: true };

/** Serves the portal API, and config.js with `config` applied. */
export async function fixture(page, { user = admin, config } = {}) {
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
 * Registers extensions in `slot` once the shell has registered it. Each is a plain
 * DOM parcel: a button named by its title, with `className` and `text`, that
 * navigates to `to`. `failures` makes the first loads fail. Loads are counted in
 * `window.slotLoads`.
 */
export async function contribute(page, slot, extensions) {
  await page.waitForFunction(
    ([key, name]) => globalThis[Symbol.for(key)]?.getSlot(name),
    [REGISTRY_KEY, slot],
  );
  await page.evaluate(
    ([key, name, list]) => {
      const registry = globalThis[Symbol.for(key)];
      window.slotLoads ??= {};
      for (const item of list) {
        const { id, title, order, to = "/apps/news", failures = 0, requirements } = item;
        const { className = "", text = title } = item;
        registry.registerExtension({
          id,
          module: "@moh-sso/slot-test",
          // EXTENSION_API_VERSION
          apiVersion: 1,
          title,
          requirements,
          defaultSlots: [{ slot: name, order }],
          load: async () => {
            const attempt = (window.slotLoads[id] ?? 0) + 1;
            window.slotLoads[id] = attempt;
            if (attempt <= failures) throw new Error("offline");
            return {
              mount: async ({ domElement, navigate }) => {
                const button = document.createElement("button");
                button.type = "button";
                button.className = className;
                button.setAttribute("aria-label", title);
                button.textContent = text;
                button.addEventListener("click", () => navigate?.(to));
                domElement.append(button);
              },
              unmount: async ({ domElement }) => domElement.replaceChildren(),
            };
          },
        });
      }
    },
    [REGISTRY_KEY, slot, extensions],
  );
}

export const slotLoads = (page) => page.evaluate(() => window.slotLoads ?? {});

/** The aria-labels of the buttons in `locator`, in document order. */
export const buttonNames = (locator) =>
  locator
    .getByRole("button")
    .evaluateAll((buttons) => buttons.map((button) => button.getAttribute("aria-label")));
