<script lang="ts">
	import { page } from "$app/state";
	import { afterNavigate, goto } from "$app/navigation";
	import { req } from "@/lib/util/api.js";
	import { getPublicWatchedPage } from "@/lib/public/api";
	import Poster from "@/lib/poster/Poster.svelte";
	import PosterList from "@/lib/poster/PosterList.svelte";
	import { store } from "@/store.svelte.js";
	import Spinner from "@/lib/Spinner.svelte";
	import PersonPoster from "@/lib/poster/PersonPoster.svelte";
	import {
		MediaTypeE,
		SearchType,
		type Media,
		type PaginationResponse,
		type SearchRequest,
		type SearchResponseMeta,
	} from "@/types";
	import { onDestroy, onMount } from "svelte";
	import Error from "@/lib/Error.svelte";
	import infScroll from "@/lib/util/infScroll.js";
	import paginatedLoader, {
		PaginatedLoaderRunFnAction,
	} from "@/lib/util/paginatedLoader.svelte.js";
	import PageTitle from "@/lib/generic/PageTitle.svelte";
	import MediaTypeFilter from "@/lib/search/MediaTypeFilter.svelte";
	import { resolve } from "$app/paths";
	import Filters from "./components/Filters.svelte";
	import FixImportModal from "@/lib/import/FixImportModal.svelte";

	let { data } = $props();

	let addByUrlOpen = $state(false);

	const scroll = infScroll({ callback: onScrollToBottom });
	const dataLoader = paginatedLoader<Media, SearchResponseMeta>(load);

	let searchType: SearchType | undefined = $derived.by(() => {
		const t = page.url.searchParams.get("type");
		if (t) {
			return t as SearchType;
		}
		return SearchType.multi;
	});

	let preferMyList: boolean = $derived.by(() => {
		const t = page.url.searchParams.get("preferMyList");
		return Boolean(t);
	});
	let showingResultsFromMyList: boolean = $derived(
		Boolean(
			dataLoader.state.data?.length > 0 && dataLoader.state.meta?.fromMyList,
		),
	);

	// The query being searched is the one in the url. `store.searchQuery` is the
	// live text in the search bar, which can be ahead of it while typing.
	let urlQuery = $derived(data?.query ? decodeURIComponent(data.query) : "");

	let nextLoadParams: SearchRequest = $derived({
		page: dataLoader.state.page + 1,
		query: urlQuery,
		type: searchType,
		preferMyList: preferMyList,
	});

	async function load(signal: AbortSignal) {
		console.debug("load: loadParams:", nextLoadParams);
		if (nextLoadParams.page === dataLoader.state.page) {
			console.warn("load: Already on this page, not loading it again!");
			return;
		}
		if (!nextLoadParams.query) {
			console.warn("load: There is no search query!");
			return;
		}
		if (!store.isAdmin) {
			// Visitors only search the owner's list (never TMDB).
			const r = await getPublicWatchedPage(
				"/public/watched",
				{
					page: nextLoadParams.page,
					q: nextLoadParams.query,
					sort: "ALPHA",
					sortDir: "asc",
				},
				signal,
			);
			scroll.dataLoaded();
			return r as unknown as PaginationResponse<Media, SearchResponseMeta>;
		}
		const r = await req.get<PaginationResponse<Media, SearchResponseMeta>>(
			`/search`,
			{
				params: nextLoadParams,
				signal,
			},
		);
		scroll.dataLoaded();
		return r;
	}

	async function onScrollToBottom() {
		// If an error is being shown, no more infinite scroll.
		if (dataLoader.state.reqLoadError) {
			return;
		}
		dataLoader.runFn();
	}

	function setActiveSearchFilter(to: SearchType | undefined) {
		console.debug("setActiveSearchFilter: to:", to);
		const curLocation = new URL(page.url);
		if (!to || searchType === to) {
			curLocation.searchParams.delete("type");
		} else {
			curLocation.searchParams.set("type", to);
		}
		// Running the goto will cause afterNavigate hook to be called,
		// which will run a fresh search, so nothing else to do here.
		goto(resolve(`/search?${curLocation.searchParams.toString()}`));
	}

	onMount(() => {
		if (!store.searchQuery && urlQuery) {
			store.searchQuery = urlQuery;
		}
		dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
	});

	afterNavigate((e) => {
		if (!e.from?.route?.id?.toLowerCase()?.includes("/search")) {
			// AfterNavigate will also be called when this page is mounted,
			// but that won't work for us since the OnMount hook also runs
			// a clean search, which can cause errors when both ran at same
			// time. We can't remove the OnMount hook since it's the only
			// hook to be ran if watcharr is first loaded at a search url.
			// `e.type` is always `goto` (that's how we search) so we can't
			// use that. The only alternative to only run this hook after a
			// navigation on the search page (query change), seems to be
			// checking the `from` property an making sure it's from the
			// `/search` route already.
			return;
		}
		console.log(
			"afterNavigate: Query changed, performing search.",
			"searchParams:",
			page.url.searchParams,
		);
		// Sync state so back/forward buttons update the search bar correctly.
		// Never do this for our own searches: the url has a trimmed (and maybe
		// already outdated) query, so it would undo what the user is typing.
		if (e.type === "popstate") {
			store.searchQuery = urlQuery;
		}
		dataLoader.abortReq("navigated away");
		dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
	});

	onDestroy(() => {
		console.debug("SEARCH PAGE DESTROYED");
		store.searchQuery = "";
		scroll.destroy();
		dataLoader.abortReq("page destroyed");
	});

	function dontPreferMyListClicked() {
		const curLocation = new URL(page.url);
		curLocation.searchParams.delete("preferMyList");
		// Running the goto will cause afterNavigate hook to be called,
		// which will run a fresh search, so nothing else to do here.
		goto(resolve(`/search?${curLocation.searchParams.toString()}`));
	}
</script>

<svelte:head>
	<title
		>Search Results{store.searchQuery
			? ` for '${store.searchQuery}'`
			: ""}</title
	>
</svelte:head>

<!-- <span style="position: sticky;top: 70px;">{curPage} / {maxContentPage}</span> -->
<div class="content">
	<div class="inner">
		{#if data?.query}
			<!-- Uses data?.query instead of store.searchQuery,
			 	so that the debounce of search is respected. -->
			{#if store.isAdmin}
				<PageTitle title="Results">
					<MediaTypeFilter
						active={searchType}
						disabled={dataLoader.state.reqLoading || showingResultsFromMyList}
						onChange={(nowActive) => {
							setActiveSearchFilter(nowActive as SearchType | undefined);
						}}
					/>
					<Filters />
					<button class="add-by-url" onclick={() => (addByUrlOpen = true)}>
						Add by URL
					</button>
				</PageTitle>
			{:else}
				<PageTitle title="Results"><span></span></PageTitle>
			{/if}

			{#if store.isAdmin && showingResultsFromMyList}
				<button
					class="from-my-list-msg plain"
					onclick={dontPreferMyListClicked}
				>
					<b>Showing results from your list.</b>
					<span>Do a full search instead?</span>
				</button>
			{/if}

			<PosterList>
				{#if dataLoader.state.data?.length > 0}
					{#each dataLoader.state.data as w, i (`${i}-${w.type}`)}
						{#if w.type === MediaTypeE.tmdbPerson}
							<PersonPoster
								id={w.ids.tmdb}
								name={w.name}
								path={w.extPosterPath}
							/>
						{:else if w.type === MediaTypeE.tmdbMovie || w.type === MediaTypeE.tmdbShow || w.type === MediaTypeE.youtubeChannel}
							<Poster
								media={w}
								bind:watched={dataLoader.state.data[i].watched}
								fluidSize
							/>
						{/if}
					{/each}
				{:else if !dataLoader.state.reqLoading && !dataLoader.state.reqLoadError}
					<!-- If search is running or we have an error, no point in showing 'no results' message. -->
					<h2 class="norm" title="Hovering over me doesn't change the facts ;(">
						No Results!
					</h2>
				{/if}
			</PosterList>

			{#if dataLoader.state.reqLoading}
				<div style="margin-bottom: 60px;">
					<Spinner />
				</div>
			{/if}

			{#if dataLoader.state.reqLoadError}
				<div style="margin-bottom: 60px;">
					<Error
						pretty="Failed to load results!"
						error={dataLoader.state.reqLoadError}
						onRetry={() => {
							dataLoader.state.reqLoadError = undefined;
							dataLoader.runFn(
								PaginatedLoaderRunFnAction.ResetIfOnFirstOrNoPage,
							);
						}}
					/>
				</div>
			{/if}
		{:else}
			<h2>No Search Query!</h2>
			{#if store.isAdmin}
				<button class="add-by-url" onclick={() => (addByUrlOpen = true)}>
					Add by URL
				</button>
			{/if}
		{/if}
	</div>
</div>

{#if addByUrlOpen && store.isAdmin}
	<FixImportModal
		title="Add by URL"
		desc="Paste a TMDB, IMDb, Letterboxd, Rotten Tomatoes or YouTube channel link."
		confirmText="Open"
		onConfirm={(c) => {
			addByUrlOpen = false;
			// The title page is where it gets a status (added) and a tier.
			goto(resolve(`/${c.mediaType}/${c.youtubeId || c.tmdbId}`));
		}}
		onClose={() => (addByUrlOpen = false)}
	/>
{/if}

<style lang="scss">
	.content {
		display: flex;
		width: 100%;
		justify-content: center;

		.inner {
			width: 100%;
			max-width: 1200px;
		}
	}

	button.add-by-url {
		width: max-content;
		margin-left: auto;
	}

	button.from-my-list-msg {
		display: flex;
		flex-flow: column;
		align-items: flex-start;
		margin: 10px auto 0 auto;
		padding: 12px 20px;
		border-radius: 10px;
		color: $text-color;
		background-color: $accent-color;
		font-size: 16px;
		user-select: none;
		transition:
			color 100ms ease,
			background-color 100ms ease;

		&:hover {
			color: $bg-color;
			background-color: $accent-color-hover;
		}
	}
</style>
