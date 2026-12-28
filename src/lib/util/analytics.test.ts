import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { allowInCsp, parseScriptUrl } from "./analytics";

const SCRIPT = "https://shynet.test/ingress/abc/script.js";

describe("parseScriptUrl", () => {
	it("is off when not set", () => {
		expect(parseScriptUrl(undefined)).toBeUndefined();
		expect(parseScriptUrl(" ")).toBeUndefined();
	});

	it("ignores values that aren't a web url", () => {
		const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
		expect(parseScriptUrl("shynet.test/script.js")).toBeUndefined();
		expect(parseScriptUrl("javascript:alert(1)")).toBeUndefined();
		expect(warn).toHaveBeenCalledTimes(2);
		warn.mockRestore();
	});

	it("parses the script url", () => {
		expect(parseScriptUrl(` ${SCRIPT} `)?.origin).toBe("https://shynet.test");
	});
});

describe("allowInCsp", () => {
	it("only extends script-src and connect-src", () => {
		expect(
			allowInCsp(
				"default-src 'self'; script-src 'self' 'nonce-x'; connect-src 'self'; img-src 'self'",
				"https://shynet.test",
			),
		).toBe(
			"default-src 'self'; script-src 'self' 'nonce-x' https://shynet.test; connect-src 'self' https://shynet.test; img-src 'self'",
		);
	});
});

describe("trackPageView", () => {
	let trackPageView: (typeof import("./analytics"))["trackPageView"];
	const scripts = () => document.head.querySelectorAll("script");

	beforeEach(async () => {
		vi.resetModules();
		({ trackPageView } = await import("./analytics"));
	});

	afterEach(() => {
		localStorage.clear();
		document.head.innerHTML = "";
		delete window.Shynet;
	});

	it("does nothing when not configured", () => {
		trackPageView(undefined);
		expect(scripts()).toHaveLength(0);
	});

	it("does not load the script for the signed in admin", () => {
		localStorage.setItem("token", "t");
		trackPageView(SCRIPT);
		expect(scripts()).toHaveLength(0);
	});

	it("loads the script once, then reports page changes", () => {
		const newPageLoad = vi.fn();
		trackPageView(SCRIPT);
		window.Shynet = { idempotency: null, newPageLoad };
		scripts()[0].dispatchEvent(new Event("load"));
		expect(newPageLoad).toHaveBeenCalledTimes(1);
		trackPageView(SCRIPT);
		expect(newPageLoad).toHaveBeenCalledTimes(2);
		expect(scripts()).toHaveLength(1);
	});

	it("does not count the first page twice", () => {
		const newPageLoad = vi.fn();
		trackPageView(SCRIPT);
		window.Shynet = { idempotency: "counted", newPageLoad };
		scripts()[0].dispatchEvent(new Event("load"));
		expect(newPageLoad).not.toHaveBeenCalled();
	});

	it("does not break when the visitor asks not to be tracked", () => {
		trackPageView(SCRIPT);
		window.Shynet = {};
		scripts()[0].dispatchEvent(new Event("load"));
		expect(() => trackPageView(SCRIPT)).not.toThrow();
	});
});
