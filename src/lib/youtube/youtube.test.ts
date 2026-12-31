import { fireEvent, render, screen } from "@testing-library/svelte";
import { describe, expect, it } from "vitest";
import { MediaTypeE } from "@/types";
import Poster from "../poster/Poster.svelte";
import LatestVideos from "./LatestVideos.svelte";
import { avatarSrc, countLabel } from "./channel";

describe("avatarSrc", () => {
	it("uses our copy for listed channels and YouTube's otherwise", () => {
		expect(avatarSrc("/yt-UCabc.jpg")).toMatch(/\/api\/img\/yt-UCabc\.jpg$/);
		expect(avatarSrc("https://yt3.googleusercontent.com/a")).toBe(
			"https://yt3.googleusercontent.com/a",
		);
		expect(avatarSrc(undefined)).toBeUndefined();
	});
});

describe("countLabel", () => {
	it("shortens like YouTube does", () => {
		expect(countLabel(573_000, "subscriber")).toBe("573K subscribers");
		expect(countLabel(1_150_000, "subscriber")).toBe("1.15M subscribers");
		expect(countLabel(1, "video")).toBe("1 video");
	});
});

describe("Poster for a channel", () => {
	it("links to the channel's page and shows its avatar on a card", () => {
		const { container } = render(Poster, {
			media: {
				type: MediaTypeE.youtubeChannel,
				ids: { youtube: "UCabc" },
				name: "Backwoods",
				extPosterPath: "https://yt3.googleusercontent.com/a",
			},
		});
		expect(screen.getByRole("link", { name: /Backwoods/ })).toHaveAttribute(
			"href",
			"/youtube/UCabc",
		);
		expect(container.querySelector(".channel-poster .avatar")).toHaveAttribute(
			"src",
			"https://yt3.googleusercontent.com/a",
		);
	});
});

describe("LatestVideos", () => {
	it("plays a video in place", async () => {
		render(LatestVideos, { videos: [{ id: "abc", name: "A video" }] });
		expect(screen.queryByTitle("Video Embed")).toBeNull();
		await fireEvent.click(screen.getByRole("button", { name: /A video/ }));
		expect(screen.getByTitle("Video Embed")).toHaveAttribute(
			"src",
			"https://www.youtube-nocookie.com/embed/abc",
		);
	});

	it("shows nothing without videos", () => {
		render(LatestVideos, { videos: [] });
		expect(screen.queryByText("Latest Videos")).toBeNull();
	});
});
