/* global document */
import { test, expect } from "@playwright/test";

// Hrefs without the ?v=<hash> the import map adds to stable module entries.
function preloadedHrefs(page, rel) {
  return page.evaluate(
    (linkRel) =>
      Array.from(document.head.querySelectorAll(`link[rel="${linkRel}"]`), (link) =>
        link.getAttribute("href").split("?")[0],
      ),
    rel,
  );
}

test("the shell preloads the current route's microfrontend before mounting it", async ({
  page,
}) => {
  // Hold the session request so the app cannot mount: any preload must come
  // from the shell's startup, not from single-spa loading the app.
  await page.route("**/ssobackend/**", () => {});
  await page.goto("/admin/users");

  await expect
    .poll(() => preloadedHrefs(page, "modulepreload"))
    .toContain("/mf/users/single-spa.js");
  const modules = await preloadedHrefs(page, "modulepreload");
  expect(modules.some((href) => href.startsWith("/packages/"))).toBe(true);
  expect(modules.some((href) => href.startsWith("/mf/clients/"))).toBe(false);
  expect(await preloadedHrefs(page, "preload")).toEqual(
    expect.arrayContaining([expect.stringMatching(/^\/mf\/users\/assets\/.+\.css$/)]),
  );
});

test("the shell preloads no microfrontend on routes that do not mount one", async ({ page }) => {
  await page.route("**/ssobackend/**", () => {});
  await page.goto("/");

  // The shell's own vendor preloads are present; no app entry is added.
  await expect.poll(() => preloadedHrefs(page, "modulepreload")).not.toHaveLength(0);
  const modules = await preloadedHrefs(page, "modulepreload");
  expect(modules.filter((href) => href.startsWith("/mf/"))).toEqual([]);
});
