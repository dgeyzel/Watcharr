/**
 * Client for the public (visitor) api, `/api/public/*`.
 *
 * Visitor pages reuse the admin components (posters, detail pages), so public
 * responses are adapted into the same `Media`/`Watched` shapes here. Public
 * responses never contain numeric ratings, so the adapted objects don't
 * either.
 */
import { noAuthReq } from "@/lib/util/api";
import {
	MediaTypeE,
	type Media,
	type MediaChannel,
	type MediaGenre,
	type MediaIDs,
	type MediaProvider,
	type MediaSeason,
	type MediaVideo,
	type PaginationResponse,
	type SupportedMedia,
	type Tag,
	type Watched,
	type WatchedStatus,
	type Tier,
} from "@/types";

export type PublicMediaType = SupportedMedia;

export interface PublicTag {
	id: number;
	name: string;
	color: string;
	bgColor: string;
}

export interface PublicWatched {
	mediaType: PublicMediaType;
	/** 0 for YouTube channels. */
	tmdbId: number;
	/** Empty unless this is a YouTube channel. */
	youtubeId: string;
	title: string;
	posterPath: string;
	releaseDate: string | null;
	status: WatchedStatus;
	/** Null when not tiered, always null for planned titles. */
	tier: Tier | null;
	review: string;
	tags: PublicTag[];
	createdAt: string;
	updatedAt: string;
}

export interface PublicWatchedPage {
	page: number;
	limit: number;
	totalPages: number;
	totalResults: number;
	results: PublicWatched[];
}

export interface PublicContent {
	mediaType: PublicMediaType;
	/** 0 for YouTube channels. */
	tmdbId: number;
	/** Empty unless this is a YouTube channel. */
	youtubeId: string;
	title: string;
	overview: string;
	posterPath: string;
	backdropPath: string;
	genres: MediaGenre[];
	homepage: string;
	releaseDate: string | null;
	releaseDateLast: string | null;
	runtime: number;
	status: string;
	videos: MediaVideo[];
	seasons: MediaSeason[];
	providers: MediaProvider[];
	providersFullListLink: string;
	channel: MediaChannel | null;
}

export interface PublicOwner {
	username: string;
	bio: string;
	avatar: { path: string; blurHash: string } | null;
}

/** Sorts the public list supports. Others fall back to date added. */
const PUBLIC_SORTS = ["DATEADDED", "ALPHA", "DATERELEASED", "TIER"];

/**
 * Keeps only the sort/filter params the public list understands.
 */
export function toPublicListParams(
	params: Record<string, unknown>,
): Record<string, unknown> {
	const out: Record<string, unknown> = {};
	for (const [k, v] of Object.entries(params)) {
		if (k === "sort") {
			if (PUBLIC_SORTS.includes(String(v))) out.sort = v;
		} else if (
			["page", "limit", "sortDir", "type", "status", "tier", "q"].includes(k)
		) {
			out[k] = v;
		}
	}
	return out;
}

function toMediaType(t: PublicMediaType): MediaTypeE {
	switch (t) {
		case "tv":
			return MediaTypeE.tmdbShow;
		case "youtube":
			return MediaTypeE.youtubeChannel;
	}
	return MediaTypeE.tmdbMovie;
}

function toIds(t: { tmdbId: number; youtubeId: string }): MediaIDs {
	return t.youtubeId ? { youtube: t.youtubeId } : { tmdb: t.tmdbId };
}

function toTag(t: PublicTag): Tag {
	return { ...t, createdAt: "", updatedAt: "", deletedAt: "" };
}

/**
 * Adapt a public watched entry to the `Watched` shape our components use.
 * `id` is 0 because visitors never get watched ids (nothing can be updated).
 */
export function publicWatchedToWatched(w: PublicWatched): Watched {
	return {
		id: 0,
		createdAt: w.createdAt,
		updatedAt: w.updatedAt,
		status: w.status,
		tier: w.tier,
		thoughts: w.review,
		pinned: false,
		tags: w.tags.map(toTag),
	};
}

export function publicWatchedToMedia(w: PublicWatched): Media {
	return {
		type: toMediaType(w.mediaType),
		ids: toIds(w),
		name: w.title,
		extPosterPath: w.posterPath || undefined,
		releaseDate: w.releaseDate ?? undefined,
		watched: publicWatchedToWatched(w),
	};
}

export function publicContentToMedia(
	c: PublicContent,
	w?: PublicWatched,
): Media {
	return {
		type: toMediaType(c.mediaType),
		ids: toIds(c),
		name: c.title,
		summary: c.overview,
		extPosterPath: c.posterPath || undefined,
		extBackdropPath: c.backdropPath || undefined,
		genres: c.genres,
		homepage: c.homepage || undefined,
		releaseDate: c.releaseDate ?? undefined,
		releaseDateLast: c.releaseDateLast ?? undefined,
		runtime: c.runtime || undefined,
		status: c.status || undefined,
		videos: c.videos,
		seasons: c.seasons,
		providers: c.providers,
		providersFullListLink: c.providersFullListLink || undefined,
		channel: c.channel ?? undefined,
		watched: w ? publicWatchedToWatched(w) : undefined,
	};
}

/**
 * Get a page of the owner's visible list, adapted for `paginatedLoader`.
 * `path` is `/public/watched` or `/public/tag/{id}/watched`.
 */
export async function getPublicWatchedPage(
	path: string,
	params: Record<string, unknown>,
	signal?: AbortSignal,
): Promise<PaginationResponse<Media, undefined>> {
	const r = await noAuthReq.get<PublicWatchedPage>(path, {
		params: toPublicListParams(params),
		signal,
	});
	return {
		page: r.page,
		limit: r.limit,
		totalPages: r.totalPages,
		totalResults: r.totalResults,
		results: r.results.map(publicWatchedToMedia),
	};
}

/**
 * Get a visible title's details and the owner's entry for it. Rejects (404)
 * when the title isn't visible. `id` is a TMDB id, or a channel id for
 * YouTube channels.
 */
export async function getPublicMedia(
	type: PublicMediaType,
	id: number | string,
): Promise<Media> {
	const [c, w] = await Promise.all([
		noAuthReq.get<PublicContent>(`/public/content/${type}/${id}`),
		noAuthReq.get<PublicWatched>(`/public/watched/${type}/${id}`),
	]);
	return publicContentToMedia(c, w);
}

export async function getPublicTags(): Promise<Tag[]> {
	const ts = await noAuthReq.get<PublicTag[]>("/public/tags");
	return ts.map(toTag);
}

export async function getPublicTag(id: number): Promise<Tag> {
	return toTag(await noAuthReq.get<PublicTag>(`/public/tag/${id}`));
}
