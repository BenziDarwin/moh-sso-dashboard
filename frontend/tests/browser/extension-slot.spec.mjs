/* global window, document, getComputedStyle */
// ExtensionSlot in a real browser, with the staged (published) @moh-sso packages
// and React from the import map: per-instance loading, errors and retry, render
// failures, reordering, configuration and access changes, late loads, focus and
// layout.
import { readFileSync } from "node:fs";
import { URL } from "node:url";
import { test, expect } from "@playwright/test";

const { imports } = JSON.parse(
  readFileSync(new URL("../../dist/import-map.json", import.meta.url)),
);

async function openFixture(page) {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/__extension-slot.html", (route) =>
    route.fulfill({
      contentType: "text/html",
      body: `<!doctype html><script>globalThis.process={env:{NODE_ENV:"production"}};</script><script type="importmap">${JSON.stringify({ imports })}</script><main id="fixture"></main>`,
    }),
  );
  await page.goto("/__extension-slot.html");
  await page.evaluate(async () => {
    const React = await import("react");
    const { createRoot } = await import("react-dom/client");
    const mf = await import("@moh-sso/microfrontend");
    const h = React.createElement;
    const SLOT = "test.widgets";
    const log = [];
    const loads = {};
    const registry = mf.createExtensionRegistry();
    registry.registerSlot({ name: SLOT, owner: "@moh-sso/test" });

    // A plain DOM parcel that shows its settings and records its lifecycle.
    const textParcel = (id) => ({
      mount: async ({ domElement, instanceId, settings }) => {
        const text = document.createElement("p");
        text.textContent = `${id} ${JSON.stringify(settings)}`;
        domElement.append(text);
        log.push(`mount ${instanceId}`);
      },
      update: async ({ domElement, instanceId, settings }) => {
        domElement.querySelector("p").textContent = `${id} ${JSON.stringify(settings)}`;
        log.push(`update ${instanceId}`);
      },
      unmount: async ({ domElement, instanceId }) => {
        domElement.replaceChildren();
        log.push(`unmount ${instanceId}`);
      },
    });
    const counted = (id, load) => async () => {
      loads[id] = (loads[id] ?? 0) + 1;
      return load(loads[id]);
    };

    // A React parcel with its own state, to see that reordering keeps it.
    function Counter({ settings }) {
      const [count, setCount] = React.useState(0);
      return h(
        "button",
        { type: "button", onClick: () => setCount((c) => c + 1) },
        `${settings.label} ${count}`,
      );
    }
    function Crash() {
      throw new Error("widget render bug");
    }
    let releaseLate;
    const late = new Promise((resolve) => {
      releaseLate = () => resolve(textParcel("late"));
    });

    const define = (id, extra) =>
      registry.registerExtension({
        id,
        module: "@moh-sso/test",
        apiVersion: mf.EXTENSION_API_VERSION,
        title: `Widget ${id}`,
        ...extra,
      });
    define("alpha", {
      load: counted("alpha", () => textParcel("alpha")),
      defaultSlots: [{ slot: SLOT, order: 1, settings: { n: 1 } }],
    });
    define("counter", {
      load: counted("counter", () => mf.createReactExtensionParcel(Counter)),
      defaultSettings: { label: "Count" },
      defaultSlots: [{ slot: SLOT, order: 2 }],
    });
    define("flaky", {
      load: counted("flaky", (attempt) => {
        if (attempt === 1) throw new Error("offline");
        return textParcel("flaky");
      }),
      defaultSlots: [{ slot: SLOT, order: 3 }],
    });
    define("crash", {
      load: counted("crash", () => mf.createReactExtensionParcel(Crash)),
      defaultSlots: [{ slot: SLOT, order: 4 }],
    });
    define("secret", {
      requirements: { requiredPermissions: ["audit:read"] },
      load: counted("secret", () => textParcel("secret")),
      defaultSlots: [{ slot: SLOT, order: 5 }],
    });
    define("late", { load: counted("late", () => late) });

    const accessFor = (permissions) => ({
      hasAllPermissions: (required) => required.every((p) => permissions.includes(p)),
      hasAnyPermission: (required) => required.some((p) => permissions.includes(p)),
      hasSystem: () => true,
      hasSystemRole: () => true,
    });

    let update;
    function Harness() {
      const [state, setState] = React.useState({
        visible: true,
        permissions: [],
        configuration: [],
      });
      update = setState;
      const access = React.useMemo(() => accessFor(state.permissions), [state.permissions]);
      return state.visible
        ? h(mf.ExtensionSlot, {
            name: SLOT,
            label: "Test widgets",
            access,
            configuration: state.configuration,
            registry,
            fallback: h("p", { id: "empty" }, "No widgets"),
          })
        : h("p", null, "Slot removed");
    }
    createRoot(document.getElementById("fixture")).render(h(Harness));

    const layer = (config) => [{ source: "test", slots: { [SLOT]: config } }];
    window.slotFixture = {
      log,
      loads,
      releaseLate: () => releaseLate(),
      configure: (config) => update((s) => ({ ...s, configuration: config ? layer(config) : [] })),
      grant: (permissions) => update((s) => ({ ...s, permissions })),
      show: (visible) => update((s) => ({ ...s, visible })),
    };
  });
  return errors;
}

const slot = (page) => page.getByRole("region", { name: "Test widgets" });
const item = (page, title) => slot(page).getByRole("region", { name: title });
const fixtureLog = (page) => page.evaluate(() => [...window.slotFixture.log]);

test("each instance loads and fails on its own, and a failed one can be retried", async ({
  page,
}) => {
  const errors = await openFixture(page);
  await expect(item(page, "Widget alpha")).toContainText('alpha {"n":1}');
  await expect(item(page, "Widget counter").getByRole("button", { name: "Count 0" })).toBeVisible();

  const flaky = item(page, "Widget flaky");
  await expect(flaky.getByRole("alert")).toContainText("Widget flaky could not be shown.");
  await expect(flaky).toHaveAttribute("data-extension-state", "failed");
  const crash = item(page, "Widget crash");
  await expect(crash.getByRole("alert")).toBeVisible(); // a render error stays in its instance
  await expect(item(page, "Widget counter").getByRole("button", { name: "Count 0" })).toBeVisible();

  await flaky.getByRole("button", { name: "Try again" }).click();
  await expect(flaky).toContainText("flaky {}");
  await expect(flaky).toHaveAttribute("data-extension-state", "mounted");
  expect(await page.evaluate(() => window.slotFixture.loads.flaky)).toBe(2);

  // The order is the configured one, and an extension the user may not see is not loaded.
  const titles = await slot(page)
    .locator("[data-extension-instance]")
    .evaluateAll((nodes) => nodes.map((node) => node.getAttribute("aria-label")));
  expect(titles).toEqual(["Widget alpha", "Widget counter", "Widget flaky", "Widget crash"]);
  expect(await page.evaluate(() => window.slotFixture.loads.secret)).toBeUndefined();
  expect(errors).toEqual([]);
});

test("reordering keeps each instance mounted with its state", async ({ page }) => {
  await openFixture(page);
  const counter = item(page, "Widget counter").getByRole("button");
  await counter.click();
  await counter.click();
  await expect(counter).toHaveText("Count 2");

  await page.evaluate(() => window.slotFixture.configure({ order: { counter: -1 } }));
  await expect(slot(page).locator("[data-extension-instance]").first()).toHaveAttribute(
    "data-extension-instance",
    "counter",
  );
  await expect(item(page, "Widget counter").getByRole("button")).toHaveText("Count 2");
  expect((await fixtureLog(page)).filter((entry) => entry.includes("counter"))).toEqual([]);
});

test("settings changes update in place, and configuration adds and removes instances", async ({
  page,
}) => {
  await openFixture(page);
  await expect(item(page, "Widget alpha")).toContainText('alpha {"n":1}');

  await page.evaluate(() =>
    window.slotFixture.configure({
      configure: { alpha: { n: 2 } },
      add: [{ extension: "alpha", key: "second", order: 0, settings: { n: 9 } }],
    }),
  );
  await expect(item(page, "Widget alpha").first()).toContainText('alpha {"n":9}');
  await expect(slot(page).locator('[data-extension-instance="alpha"]')).toContainText(
    'alpha {"n":2}',
  );
  await expect.poll(() => fixtureLog(page)).toContain("update alpha");
  const log = await fixtureLog(page);
  expect(log).toContain("mount alpha:second");
  expect(log).not.toContain("unmount alpha"); // updated in place, not remounted

  await page.evaluate(() => window.slotFixture.configure({ remove: ["alpha"] }));
  await expect(slot(page).locator('[data-extension-instance="alpha"]')).toHaveCount(0);
  await expect.poll(() => fixtureLog(page)).toContain("unmount alpha");

  await page.evaluate(() =>
    window.slotFixture.configure({ remove: ["alpha", "counter", "flaky", "crash"] }),
  );
  await expect(page.locator("#empty")).toHaveText("No widgets");
  await expect(page.getByRole("region", { name: "Test widgets" })).toHaveCount(0);
});

test("access changes show and hide instances, loading only what becomes visible", async ({
  page,
}) => {
  await openFixture(page);
  await expect(item(page, "Widget alpha")).toBeVisible();
  await expect(item(page, "Widget secret")).toHaveCount(0);

  await page.evaluate(() => window.slotFixture.grant(["audit:read"]));
  await expect(item(page, "Widget secret")).toContainText("secret {}");
  expect(await page.evaluate(() => window.slotFixture.loads.secret)).toBe(1);

  await page.evaluate(() => window.slotFixture.grant([]));
  await expect(item(page, "Widget secret")).toHaveCount(0);
  await expect.poll(() => fixtureLog(page)).toContain("unmount secret");
});

test("a load that finishes after its slot is gone never mounts or leaves anything behind", async ({
  page,
}) => {
  await openFixture(page);
  await page.evaluate(() =>
    window.slotFixture.configure({ add: [{ extension: "late", order: 0 }] }),
  );
  await expect(item(page, "Widget late")).toHaveAttribute("data-extension-state", "loading");
  await expect(item(page, "Widget late").getByRole("status")).toHaveText("Loading Widget late…");

  await page.evaluate(() => window.slotFixture.show(false));
  await page.evaluate(() => window.slotFixture.releaseLate());
  await expect(page.getByText("Slot removed")).toBeVisible();
  await expect.poll(() => fixtureLog(page)).toContain("unmount alpha");
  const log = await fixtureLog(page);
  expect(log).not.toContain("mount late");
  expect(await page.locator("[data-extension-instance]").count()).toBe(0);
});

test("removing the instance that has focus keeps focus in the slot", async ({ page }) => {
  await openFixture(page);
  const counter = item(page, "Widget counter").getByRole("button");
  await counter.focus();
  await expect(counter).toBeFocused();

  await page.evaluate(() => window.slotFixture.configure({ remove: ["counter"] }));
  await expect(item(page, "Widget counter")).toHaveCount(0);
  await expect(slot(page)).toBeFocused();
});

test("the slot's grid adapts to narrow and wide screens", async ({ page }) => {
  await openFixture(page);
  await expect(item(page, "Widget alpha")).toBeVisible();
  const columns = () =>
    slot(page).evaluate((node) => getComputedStyle(node).gridTemplateColumns.split(" ").length);

  await page.setViewportSize({ width: 1280, height: 900 });
  expect(await columns()).toBeGreaterThanOrEqual(3);
  await page.setViewportSize({ width: 360, height: 800 });
  await expect.poll(columns).toBe(1);
  const overflowing = await slot(page)
    .locator("[data-extension-instance]")
    .evaluateAll((nodes) => nodes.filter((node) => node.scrollWidth > node.clientWidth + 1).length);
  expect(overflowing).toBe(0);
});
