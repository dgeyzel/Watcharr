import { baseURL } from "@/lib/util/api";

/**
 * Url of a channel's avatar. Listed channels have a copy on our server (a
 * path like posters have), others link to YouTube's.
 */
export function avatarSrc(path: string | undefined): string | undefined {
	if (!path) return undefined;
	return path.startsWith("/") ? `${baseURL}/img${path}` : path;
}

const compact = new Intl.NumberFormat("en", {
	notation: "compact",
	maximumSignificantDigits: 3,
});

/** 573000, "subscriber" -> "573K subscribers" */
export function countLabel(n: number, what: string): string {
	return `${compact.format(n)} ${what}${n === 1 ? "" : "s"}`;
}

export function videoThumbnail(videoId: string): string {
	return `https://i.ytimg.com/vi/${encodeURIComponent(videoId)}/mqdefault.jpg`;
}

export function videoEmbed(videoId: string): string {
	return `https://www.youtube-nocookie.com/embed/${encodeURIComponent(videoId)}`;
}
