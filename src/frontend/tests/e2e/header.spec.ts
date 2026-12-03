import { expect, test, type Page } from "@playwright/test";

test.describe("Header Settings", () => {
  test.beforeEach(async ({ page }) => {
    // Mock auth disabled to access layout directly
    await page.route("**/auth", async (route) => route.fulfill({ json: { enabled: false } }));
    await page.route("**/groups?with_rules=true", async (route) =>
      route.fulfill({ json: { groups: [] } }),
    );
    await page.route("**/interfaces", async (route) => route.fulfill({ json: { interfaces: [] } }));
    await page.goto("/");
  });

  test("should display version", async ({ page }) => {
    const version = page.locator(".app-brand .brand-version");
    await expect(version).toBeVisible();
    await expect(version).not.toBeEmpty();
    await expect(version).not.toHaveText("0.0.0");
    await expect(page.locator(".app-brand .brand-channel")).toHaveCount(0);
    await expect(page.locator(".header-settings .version-text")).toHaveCount(0);
  });

  test("restores WebUI when saved browser state is malformed", async ({ page }) => {
    for (const key of ["auth", "locale", "active_tab"]) {
      await page.evaluate((name) => localStorage.setItem(name, "null"), key);
      await page.reload();
      await expect(page.locator(".app-brand")).toBeVisible();
      await expect(page.getByRole("tab", { name: /groups|группы/i })).toBeVisible();
    }
  });

  test("shows the running Neo version in green and an upgrade arrow only when newer", async ({ page }) => {
    await page.route("**/system/update/check", (route) =>
      route.fulfill({
        json: {
          currentVersion: "0",
          latestVersion: "1",
          available: true,
          releaseUrl: "https://github.com/dm4web/magitrickle/releases/tag/1",
        },
      }),
    );
    await page.reload();

    const current = page.locator(".app-brand .brand-version");
    await expect(current).toHaveText("0");
    const successColor = await page.evaluate(() => {
      const sample = document.createElement("span");
      sample.style.color = "var(--color-success)";
      document.body.appendChild(sample);
      const color = getComputedStyle(sample).color;
      sample.remove();
      return color;
    });
    await expect(current).toHaveCSS("color", successColor);
    const arrow = page.locator(".app-brand .brand-update");
    await expect(arrow).toBeVisible();
    await expect(page.locator(".app-brand .brand-version .brand-update")).toHaveCount(1);
    await expect(arrow.locator("svg")).toHaveAttribute("width", "12");
    const versionBox = await current.boundingBox();
    const arrowBox = await arrow.boundingBox();
    expect(versionBox).not.toBeNull();
    expect(arrowBox).not.toBeNull();
    expect(arrowBox!.x).toBeGreaterThan(versionBox!.x);
    expect(arrowBox!.x + arrowBox!.width).toBeLessThanOrEqual(versionBox!.x + versionBox!.width);
    await expect(arrow).not.toHaveAttribute("href", /./);
    await arrow.click();
    const updateDialog = page.locator('[data-dialog-content][data-state="open"]');
    await expect(updateDialog).toBeVisible();
    await expect(updateDialog.getByText("Installed version")).toBeVisible();
    await expect(updateDialog.getByText("New version")).toBeVisible();
    await expect(updateDialog.getByText("Updating from WebUI is not available yet.", { exact: false })).toBeVisible();
    await expect(updateDialog.getByRole("link", { name: "View release" })).toHaveAttribute(
      "href",
      "https://github.com/dm4web/magitrickle/releases/tag/1",
    );
    await page.keyboard.press("Escape");
    await expect(updateDialog).not.toBeVisible();

    await page.route("**/system/update/check", (route) =>
      route.fulfill({ json: { currentVersion: "1", latestVersion: "1", available: false } }),
    );
    await page.reload();
    await expect(current).toHaveText("1");
    await expect(arrow).toHaveCount(0);
    await expect(current).not.toHaveClass(/has-update/);
    const regularColor = await page.evaluate(() => {
      const sample = document.createElement("span");
      sample.style.color = "var(--text-2)";
      document.body.appendChild(sample);
      const color = getComputedStyle(sample).color;
      sample.remove();
      return color;
    });
    await expect(current).toHaveCSS("color", regularColor);
  });

  test("checks for updates on each WebUI visit", async ({ page }) => {
    let requests = 0;
    await page.route("**/system/update/check", (route) => {
      requests += 1;
      return route.fulfill({
        json: { currentVersion: "2", latestVersion: "2", available: false },
      });
    });

    await page.reload();
    await expect.poll(() => requests).toBe(1);
    await page.reload();
    await expect.poll(() => requests).toBe(2);
    await expect(page.locator(".app-brand .brand-update")).toHaveCount(0);
  });

  test("installs an update from the version dialog and reconnects", async ({ page }) => {
    let started = false;
    let polls = 0;
    await page.route("**/system/update/check", (route) =>
      route.fulfill({ json: { currentVersion: "7", latestVersion: "8", available: true, installSupported: true } }),
    );
    await page.route("**/system/update/install", (route) => {
      expect(route.request().method()).toBe("POST");
      expect(route.request().postDataJSON()).toEqual({ version: "8" });
      expect(route.request().headers()["x-magitrickle-update"]).toBe("1");
      started = true;
      return route.fulfill({ status: 202, json: { supported: true, currentVersion: "7", target: "8", state: "running", phase: "install" } });
    });
    await page.route("**/system/update/status", (route) => {
      if (!started) return route.fulfill({ json: { supported: true, currentVersion: "7", state: "idle" } });
      polls++;
      if (polls === 1) return route.abort();
      return route.fulfill({ json: { supported: true, currentVersion: "8", target: "8", state: "succeeded", phase: "restart" } });
    });
    await page.reload();
    await page.locator(".brand-update").click();
    await page.getByRole("button", { name: "Install update", exact: true }).click();
    await expect(page.getByText("Reconnecting to server...")).toBeVisible();
    await expect(page.getByRole("button", { name: "Installing update" })).toBeDisabled();
    await expect(page.getByRole("button", { name: "Reload page" })).toBeVisible();
    await expect(page.locator(".brand-version")).toHaveText("8");
    await expect(page.getByText("Update installed. Reload the page to use the new interface.")).toBeVisible();
  });

  test("should rotate locale", async ({ page }) => {
    const localeBtn = page.locator(".locale button");

    // Get initial text (flag)
    const initialText = await localeBtn.textContent();

    await expect(page.getByRole("tab", { name: "Groups" })).toBeVisible();
    await localeBtn.click();
    await expect(localeBtn).not.toHaveText(initialText || "");
    await expect(page.getByRole("tab", { name: "Группы" })).toBeVisible();
    await expect(page.locator("html")).toHaveAttribute("lang", "ru");
    await page.reload();
    await expect(page.getByRole("tab", { name: "Группы" })).toBeVisible();
    await localeBtn.click();
    await expect(page.getByRole("tab", { name: "Groups" })).toBeVisible();
  });

  test("should open info dialog", async ({ page }) => {
    const infoBtn = page.locator(".info button");
    await expect(infoBtn).toBeVisible();

    await infoBtn.click();

    // Check dialog title
    const dialog = page.locator("[data-dialog-content]");
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("About", { exact: true })).toBeVisible();

    // Check for some content
    await expect(dialog.locator("text=Official website")).toBeVisible();
    await expect(dialog.locator("text=Bug Tracker")).toBeVisible();

    // Close dialog
    await page.keyboard.press("Escape");
    await expect(dialog).not.toBeVisible();
  });
});

type ThemeMode = "system" | "light" | "dark";

async function selectTheme(page: Page, mode: ThemeMode) {
  await page.locator(".theme-switch [data-select-trigger]").click();
  await page.locator('[data-select-item][data-value="' + mode + '"]').click();
}

test("system theme tracks OS and explicit themes override it", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("/");
  const trigger = page.locator(".theme-switch [data-select-trigger]");
  await expect(trigger).toContainText("System");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");

  await page.emulateMedia({ colorScheme: "dark" });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");

  await selectTheme(page, "light");
  await expect(trigger).toContainText("Light");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await page.emulateMedia({ colorScheme: "dark" });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await page.reload();
  await expect(page.locator(".theme-switch [data-select-trigger]")).toContainText("Light");

  await selectTheme(page, "dark");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");

  await selectTheme(page, "system");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
});

test("theme trigger keeps a compact label and arrow in both languages", async ({ page }) => {
  await page.goto("/");
  const trigger = page.locator(".theme-switch [data-select-trigger]");
  const measure = () =>
    trigger.evaluate((root) => {
      const label = root.querySelector(".theme-label")!.getBoundingClientRect();
      const arrow = root.querySelector(":scope > svg")!.getBoundingClientRect();
      return arrow.left - label.right;
    });

  for (const mode of ["system", "light", "dark"] as const) {
    await selectTheme(page, mode);
    const gap = await measure();
    expect(gap).toBeGreaterThanOrEqual(3);
    expect(gap).toBeLessThanOrEqual(9);
  }

  await page.locator(".locale button").click();
  await expect(trigger.locator(".theme-label")).toHaveText("Тёмная");
  expect(await measure()).toBeGreaterThanOrEqual(3);
  expect(await measure()).toBeLessThanOrEqual(9);

  await page.setViewportSize({ width: 390, height: 844 });
  const containment = await trigger.evaluate((root) => {
    const shell = root.getBoundingClientRect();
    return shell.left >= 0 && shell.right <= innerWidth + 1;
  });
  expect(containment).toBe(true);
});

test("shared theme selector keeps its checkmark and selected state on mouse leave", async ({
  page,
}) => {
  await page.goto("/");
  await selectTheme(page, "dark");
  const trigger = page.locator(".theme-switch [data-select-trigger]");
  await trigger.click();

  const selected = page.locator('[data-select-item][data-value="dark"]');
  const other = page.locator('[data-select-item][data-value="light"]');
  await expect(selected).toHaveAttribute("data-selected", "");
  await expect(selected.locator(".option-check svg")).toBeVisible();
  await expect(other.locator(".option-check svg")).toHaveCount(0);

  const background = await selected.evaluate((el) => getComputedStyle(el).backgroundColor);
  await other.hover();
  await page.mouse.move(15, 300);
  await expect(selected).toHaveAttribute("data-selected", "");
  expect(await selected.evaluate((el) => getComputedStyle(el).backgroundColor)).toBe(background);

  await page.keyboard.press("Escape");
  await expect(page.locator("[data-select-content]")).toHaveCount(0);
  await trigger.focus();
  await page.keyboard.press("Enter");
  await expect(page.locator('[data-select-item][data-value="dark"]')).toBeVisible();
  await page.keyboard.press("Escape");
});
