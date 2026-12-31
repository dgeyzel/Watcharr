import type { Page } from "@playwright/test";
import { asAdmin, expect, test } from "./fixtures";

// The pages carry a Content-Security-Policy (kit.csp in svelte.config.js). A
// blocked script, style or image doesn't always break a test on its own, so
// fail on any violation the browser reports.
function collectViolations(page: Page): string[] {
	const violations: string[] = [];
	page.on("console", (msg) => {
		if (/Content Security Policy/i.test(msg.text())) {
			violations.push(`${page.url()}: ${msg.text()}`);
		}
	});
	return violations;
}

async function visit(page: Page, path: string) {
	await page.goto(path);
	await page.waitForLoadState("networkidle");
}

test.describe("content security policy", () => {
	test("pages send the policy and the security headers", async ({ page }) => {
		const res = await page.goto("/");
		const h = res!.headers();
		expect(h["content-security-policy"]).toContain("script-src 'self'");
		expect(h["content-security-policy"]).toContain("frame-ancestors 'none'");
		// The :3080 exception is for the dev server only. The other host
		// is the web analytics one (PUBLIC_SHYNET_SCRIPT_URL).
		expect(h["content-security-policy"]).toContain(
			"connect-src 'self' https://shynet.test;",
		);
		expect(h["x-frame-options"]).toBe("DENY");
		expect(h["x-content-type-options"]).toBe("nosniff");
		expect(h["strict-transport-security"]).toContain("max-age=");
		expect(h["access-control-allow-origin"]).toBeUndefined();
	});

	test("visitor pages have no violations", async ({ page }) => {
		const violations = collectViolations(page);
		for (const path of [
			"/",
			"/movie/550",
			"/tv/1396",
			"/youtube/UCbackwoods_test_channel",
			"/stats",
			"/admin",
		]) {
			await visit(page, path);
		}
		expect(violations).toEqual([]);
	});

	test("admin pages have no violations", async ({ page, adminToken }) => {
		const violations = collectViolations(page);
		await asAdmin(page, adminToken, "/");
		for (const path of [
			"/movie/550",
			"/tv/1396",
			"/profile",
			"/server",
			"/import",
			"/discover",
		]) {
			await visit(page, path);
		}
		expect(violations).toEqual([]);
	});
});
