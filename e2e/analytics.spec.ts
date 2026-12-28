import type { Page } from "@playwright/test";
import { asAdmin, expect, test } from "./fixtures";

// Must match PUBLIC_SHYNET_SCRIPT_URL in playwright.config.ts.
const SCRIPT = "https://shynet.test/ingress/e2e/script.js";

// Stands in for Shynet: its script posts the page url for every page view.
async function stubShynet(page: Page) {
	const views: string[] = [];
	await page.route(SCRIPT, async (route) => {
		const req = route.request();
		if (req.method() === "GET") {
			return route.fulfill({
				contentType: "application/javascript",
				body: `var Shynet = {
					idempotency: null,
					newPageLoad: function () {
						Shynet.idempotency = String(Math.random());
						fetch("${SCRIPT}", { method: "POST", body: location.pathname });
					},
				};
				window.addEventListener("load", Shynet.newPageLoad);`,
			});
		}
		views.push(req.postData() ?? "");
		return route.fulfill({
			headers: { "access-control-allow-origin": "*" },
			body: "{}",
		});
	});
	return views;
}

test.describe("web analytics", () => {
	test("counts each page a visitor opens once, not searches", async ({
		page,
	}) => {
		const views = await stubShynet(page);
		await page.goto("/");
		await expect.poll(() => views).toEqual(["/"]);

		const search = page.getByPlaceholder("Search").first();
		await search.click();
		await page.keyboard.type("figh");
		await page.waitForURL(/query=figh&/);
		await page.keyboard.type("t");
		await page.waitForURL(/query=fight&/);
		await page.goBack();
		await page.goBack();
		await expect(page).toHaveURL(/\/$/);
		await expect.poll(() => views).toEqual(["/", "/search", "/"]);
	});

	test("never counts the signed in admin", async ({ page, adminToken }) => {
		const views = await stubShynet(page);
		await page.addInitScript(
			(t) => localStorage.setItem("token", t),
			adminToken,
		);
		await asAdmin(page, adminToken, "/");
		await page.goto("/movie/550");
		await page.waitForLoadState("networkidle");
		expect(views).toEqual([]);
	});
});
