import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("$app/environment", () => ({ browser: true }));
vi.mock("./lib/util/theme", () => ({ toggleTheme: vi.fn() }));

/** Load a fresh store, which restores itself from localStorage. */
async function loadStore() {
	vi.resetModules();
	return (await import("./store.svelte")).store;
}

describe("restoring the saved sort", () => {
	beforeEach(() => localStorage.clear());

	it("uses tier, S first, when nothing is saved", async () => {
		const store = await loadStore();
		expect(store.activeSort).toEqual(["TIER", "DOWN"]);
		expect(store.sortAndFiltersForQueryParams).toEqual({
			sort: "TIER",
			sortDir: "desc",
		});
	});

	it("drops the old date added default", async () => {
		localStorage.setItem("activeFilter", '["DATEADDED","DOWN"]');
		expect((await loadStore()).activeSort).toEqual(["TIER", "DOWN"]);
		expect(localStorage.getItem("activeFilter")).toBeNull();
	});

	it("keeps any other sort saved under the old key", async () => {
		localStorage.setItem("activeFilter", '["ALPHA","UP"]');
		expect((await loadStore()).activeSort).toEqual(["ALPHA", "UP"]);
		// Still there on the next visit.
		expect((await loadStore()).activeSort).toEqual(["ALPHA", "UP"]);
	});

	it("remembers date added when picked from now on", async () => {
		(await loadStore()).activeSort = ["DATEADDED", "DOWN"];
		expect((await loadStore()).activeSort).toEqual(["DATEADDED", "DOWN"]);
	});
});
