import { expect } from "@playwright/test";

export async function expectPinnedPanelActions(panel) {
  const footer = panel.locator(".app-side-panel__action-host > .moh-panel-actions:visible");
  await expect(footer).toHaveCount(1);
  await expect(footer).toBeInViewport();
  await expect
    .poll(async () => {
      const frame = await panel.boundingBox();
      const actions = await footer.boundingBox();
      return Math.abs(frame.y + frame.height - actions.y - actions.height);
    })
    .toBeLessThan(2);
  const body = panel.locator(".app-side-panel__body");
  const top = (await footer.boundingBox()).y;
  await body.evaluate((element) => {
    element.scrollTop = element.scrollHeight;
  });
  await expect.poll(async () => Math.abs((await footer.boundingBox()).y - top)).toBeLessThan(2);
}
