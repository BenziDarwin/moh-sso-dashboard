/* global document */
import { test, expect } from "@playwright/test";
import { expectPinnedPanelActions } from "./panel-assertions.mjs";

test("the shared panel owns static and stateful actions and restores nested tasks", async ({
  page,
}) => {
  // A local harness exercises the published UI API without sending API requests.
  await page.route("**/ssobackend/**", (route) =>
    route.fulfill({ status: 401, json: { success: false } }),
  );
  await page.goto("/");
  await page.evaluate(async () => {
    const React = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { HeaderPanelProvider, useHeaderPanel, usePanelActions } =
      await import("/packages/ui/index.js");
    const h = React.createElement;
    function Nested({ done }) {
      usePanelActions(h("button", { onClick: done }, "Finish nested task"));
      return h("p", null, "Nested task content");
    }
    function Stateful() {
      const [count, setCount] = React.useState(0);
      const [nested, setNested] = React.useState(false);
      usePanelActions(
        h("button", { onClick: () => setCount((value) => value + 1) }, `Count ${count}`),
      );
      return nested
        ? h(Nested, { done: () => setNested(false) })
        : h("button", { onClick: () => setNested(true) }, "Open nested task");
    }
    function Harness() {
      const { openPanel, closePanel } = useHeaderPanel();
      return h(
        "div",
        null,
        h(
          "button",
          {
            onClick: () =>
              openPanel({
                title: "Static actions",
                content: h("p", null, "Static body"),
                actions: h("button", { onClick: closePanel }, "Close static"),
              }),
          },
          "Open static panel",
        ),
        h(
          "button",
          { onClick: () => openPanel({ title: "Stateful actions", content: h(Stateful) }) },
          "Open stateful panel",
        ),
        h(
          "button",
          {
            onClick: () =>
              openPanel({
                title: "Legacy actions",
                content: h("p", null, "Legacy body"),
                primaryActionLabel: "Finish legacy",
                onPrimaryAction: closePanel,
              }),
          },
          "Open legacy panel",
        ),
      );
    }
    const host = document.createElement("div");
    document.body.appendChild(host);
    createRoot(host).render(h(HeaderPanelProvider, null, h(Harness)));
  });
  await page.getByRole("button", { name: "Open static panel" }).click();
  const panel = page.getByRole("dialog");
  await expectPinnedPanelActions(panel);
  await expect(panel.locator(".app-side-panel__body button")).toHaveCount(0);
  await panel.getByRole("button", { name: "Close static" }).click();
  await expect(panel).toHaveCount(0);
  await page.getByRole("button", { name: "Open stateful panel" }).click();
  await expectPinnedPanelActions(panel);
  const footer = panel.locator(".app-side-panel__action-host");
  await footer.getByRole("button", { name: "Count 0" }).click();
  await expect(footer.getByRole("button", { name: "Count 1" })).toBeVisible();
  await panel.getByRole("button", { name: "Open nested task" }).click();
  await expectPinnedPanelActions(panel);
  await expect(footer.getByRole("button", { name: "Count 1" })).toHaveCount(0);
  await footer.getByRole("button", { name: "Finish nested task" }).click();
  await expect(footer.getByRole("button", { name: "Count 1" })).toBeVisible();
  await panel.getByRole("button", { name: "Close panel", exact: true }).click();
  await page.getByRole("button", { name: "Open static panel" }).click();
  await expect(footer.getByRole("button", { name: "Count 1" })).toHaveCount(0);
  await footer.getByRole("button", { name: "Close static" }).click();
  await page.getByRole("button", { name: "Open legacy panel" }).click();
  await panel.getByRole("button", { name: "Finish legacy" }).click();
  await expect(panel).toHaveCount(0);
});
