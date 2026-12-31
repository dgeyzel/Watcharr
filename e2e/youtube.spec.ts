import { asAdmin, expect, newVisitorPage, test } from "./fixtures";

// Seeded (server/cmd/seed) from server/testdata/youtube: watching, tier B. The
// server under test can't reach YouTube, so the page shows the saved details.
const CHANNEL = "/youtube/UCbackwoods_test_channel";

test.describe("YouTube channels", () => {
	test("visitors see the poster and page like any other title", async ({
		page,
	}) => {
		await page.goto("/");
		const poster = page
			.locator("ul li")
			.filter({ has: page.locator("h2", { hasText: "Backwoods Test" }) });
		await expect(poster.getByRole("img", { name: "Tier: B" })).toBeVisible();
		// The avatar is served by our server.
		const avatar = poster.locator(".channel-poster .avatar");
		await expect(avatar).toHaveAttribute("src", /\/api\/img\/yt-/);
		await expect
			.poll(() => avatar.evaluate((i: HTMLImageElement) => i.naturalWidth))
			.toBe(90);

		await page.goto(CHANNEL);
		await expect(
			page.getByRole("link", { name: "Backwoods Test" }),
		).toBeVisible();
		await expect(page.getByRole("img", { name: "Tier: B" })).toBeVisible();
		await expect(page.getByText("A seeded review of a channel.")).toBeVisible();
		await expect(
			page.getByRole("link", { name: "View on YouTube" }),
		).toHaveAttribute("href", /youtube\.com/);
		await expect(page.locator(".rating, .other-side")).toHaveCount(0);
	});

	test("filter by type", async ({ page }) => {
		await page.goto("/");
		await page.locator("button.filter").click();
		await page.getByRole("button", { name: "YOUTUBE", exact: true }).click();
		const titles = page.locator("ul li h2");
		await expect(titles).toHaveCount(1);
		await expect(titles.first()).toContainText("Backwoods Test");
	});

	test("unlisted channels are not found for visitors", async ({ page }) => {
		await page.goto("/youtube/UCsome_other_channel_000");
		await expect(page.getByText("Channel not found")).toBeVisible();
	});

	test("admin changes the tier and hides it", async ({
		page,
		adminToken,
		browser,
	}) => {
		await asAdmin(page, adminToken, CHANNEL);
		const picker = page.getByRole("toolbar", { name: "Tier" });
		const visitor = await newVisitorPage(browser);
		const hidden = page.locator(".hidden-toggle");
		try {
			await picker.getByRole("button", { name: "Tier S" }).click();
			await expect(
				picker.getByRole("button", { name: "Tier S" }),
			).toHaveAttribute("aria-pressed", "true");
			await visitor.goto(CHANNEL);
			await expect(visitor.getByRole("img", { name: "Tier: S" })).toBeVisible();

			await hidden.click();
			await expect(
				page.getByText("Hidden from visitors").first(),
			).toBeVisible();
			await expect(async () => {
				await visitor.goto(CHANNEL);
				await expect(visitor.getByText("Channel not found")).toBeVisible({
					timeout: 1000,
				});
			}).toPass();

			// Back to the seeded state.
			await hidden.click();
			await picker.getByRole("button", { name: "Tier B" }).click();
			await expect(async () => {
				await visitor.goto(CHANNEL);
				await expect(visitor.getByRole("img", { name: "Tier: B" })).toBeVisible(
					{ timeout: 1000 },
				);
			}).toPass();
		} finally {
			await visitor.context().close();
		}
	});
});
