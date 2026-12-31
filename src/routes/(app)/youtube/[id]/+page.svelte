<script lang="ts">
	import Spinner from "@/lib/Spinner.svelte";
	import { req, updateWatched } from "@/lib/util/api";
	import { getPublicMedia } from "@/lib/public/api";
	import { ReqerError } from "@/lib/util/fetch";
	import PublicReview from "@/lib/content/PublicReview.svelte";
	import HiddenToggle from "@/lib/content/HiddenToggle.svelte";
	import NotFound from "@/lib/content/NotFound.svelte";
	import { store } from "@/store.svelte";
	import type { Media, WatchedStatus } from "@/types";
	import Activity from "@/lib/Activity.svelte";
	import Title from "@/lib/content/Title.svelte";
	import Icon from "@/lib/Icon.svelte";
	import Error from "@/lib/Error.svelte";
	import tooltip from "@/lib/actions/tooltip.js";
	import AddToTagButton from "@/lib/tag/AddToTagButton.svelte";
	import PageBackdrop from "@/lib/generic/PageBackdrop.svelte";
	import MyReview from "@/lib/content/MyReview.svelte";
	import ExpandableText from "@/lib/content/ExpandableText.svelte";
	import WatchedDeleteBtn from "@/lib/content/WatchedDeleteBtn.svelte";
	import { activityRemovedHook } from "@/lib/activity.js";
	import ChannelPoster from "@/lib/youtube/ChannelPoster.svelte";
	import LatestVideos from "@/lib/youtube/LatestVideos.svelte";
	import { avatarSrc, countLabel } from "@/lib/youtube/channel";

	let { data } = $props();

	let channel: Media | undefined = $state();
	let pageError: unknown | undefined = $state();
	// No such channel, or a visitor asked for one that is not visible.
	let notFound = $state(false);

	const avatar = $derived(avatarSrc(channel?.extPosterPath));

	$effect(() => {
		const id = data.channelId;
		// The admin can open any channel, visitors only see ones on the
		// owner's (visible) list.
		const isAdmin = store.isAdmin;
		// Ignore the response if another channel was opened meanwhile.
		let outdated = false;
		channel = undefined;
		pageError = undefined;
		notFound = false;
		if (!id) return;
		(async () => {
			try {
				const resp = isAdmin
					? await req.get<Media>(`/content/youtube/${id}`)
					: await getPublicMedia("youtube", id);
				if (!outdated) channel = resp;
			} catch (err) {
				if (outdated) return;
				if (err instanceof ReqerError && err.response?.status === 404) {
					notFound = true;
				} else {
					pageError = err;
				}
			}
		})();
		return () => {
			outdated = true;
		};
	});

	async function contentChanged(
		newStatus?: WatchedStatus,
		newRating?: number,
		newThoughts?: string,
		pinned?: boolean,
	): Promise<boolean> {
		try {
			if (!channel || !data.channelId) {
				console.error("contentChanged: no channel");
				return false;
			}
			channel.watched = await updateWatched(channel.watched, {
				contentId: data.channelId,
				contentType: "youtube",
				status: newStatus,
				rating: newRating,
				thoughts: newThoughts,
				pinned: pinned,
			});
			return true;
		} catch {
			return false;
		}
	}
</script>

<svelte:head>
	<title>{channel?.name ? `${channel.name} - ` : ""}YouTube Channel</title>
</svelte:head>

{#if pageError}
	<Error pretty="Failed to load channel!" error={pageError} />
{:else if notFound}
	<NotFound what="Channel" />
{:else if !channel}
	<Spinner />
{:else}
	{#if channel.extBackdropPath}
		<PageBackdrop src={channel.extBackdropPath} />
	{:else if avatar}
		<PageBackdrop src={avatar} blur />
	{/if}
	<div>
		<div class="content">
			<div class="details-wrap">
				<div class="details-container">
					{#if avatar}
						<div class="poster">
							<ChannelPoster src={avatar} name={channel.name} />
						</div>
					{/if}

					<div class="details">
						<Title
							title={channel.name}
							homepage={channel.homepage}
							releaseDate={channel.releaseDate
								? new Date(channel.releaseDate)
								: undefined}
						/>

						<span class="quick-info">
							<span class="kind"><Icon i="youtube" wh={24} />Channel</span>
							{#if channel.channel?.handle}
								<span>{channel.channel.handle}</span>
							{/if}
							{#if channel.channel?.subscribers}
								<span>
									{countLabel(channel.channel.subscribers, "subscriber")}
								</span>
							{/if}
							{#if channel.channel?.videoCount}
								<span>{countLabel(channel.channel.videoCount, "video")}</span>
							{/if}
						</span>

						<ExpandableText
							text={channel.summary}
							style="margin-bottom: 18px;"
						/>

						<div class="btns">
							<a
								class="btn"
								href={channel.homepage}
								rel="external noopener"
								target="_blank"
							>
								View on YouTube
							</a>
							{#if store.isAdmin && channel.watched}
								<div class="other-side">
									<AddToTagButton watchedItem={channel.watched} />
									<button
										onclick={() =>
											contentChanged(
												undefined,
												undefined,
												undefined,
												!channel?.watched?.pinned,
											)}
										use:tooltip={{
											text: `${channel.watched.pinned ? "Unpin from" : "Pin to"} top of list`,
											pos: "bot",
										}}
									>
										<Icon
											i={channel.watched.pinned ? "unpin" : "pin"}
											wh={19}
										/>
									</button>
									<WatchedDeleteBtn
										watchedId={channel.watched.id}
										mediaName={channel.name}
										onDelete={() => {
											if (channel) {
												channel.watched = undefined;
											}
										}}
									/>
								</div>
							{/if}
						</div>
					</div>
				</div>
			</div>

			{#if store.isAdmin}
				<MyReview
					watched={channel.watched}
					contentTitle={channel.name}
					onRatingChanged={(n) => contentChanged(undefined, n)}
					onStatusChanged={(n) => contentChanged(n)}
					onThoughtsChanged={(newThoughts) => {
						return contentChanged(undefined, undefined, newThoughts);
					}}
				/>
				{#if channel.watched}
					<HiddenToggle bind:watched={channel.watched} />
				{/if}
			{:else if channel.watched}
				<PublicReview watched={channel.watched} />
			{/if}
		</div>

		<div class="page">
			<LatestVideos videos={channel.channel?.videos ?? []} />

			{#if store.isAdmin && channel.watched}
				<Activity
					activity={channel.watched.activity}
					onRemoved={(a) => activityRemovedHook(channel?.watched, a)}
				/>
			{/if}
		</div>
	</div>
{/if}

<style lang="scss">
	@use "../../../../lib/content/page.scss";

	.content {
		position: relative;
		color: white;

		.poster {
			/* Same as PosterImage. */
			flex-shrink: 0;
			align-self: flex-start;
			width: 245px;
			overflow: hidden;
			box-shadow: 0px 0px 14px -4px #000;
			border-radius: 12px;

			@media screen and (max-width: 630px) {
				align-self: center;
			}
		}

		.details-container .details {
			min-width: 0;

			.quick-info {
				display: flex;
				flex-wrap: wrap;
				align-items: center;
				gap: 4px 10px;
				margin-bottom: 8px;

				.kind {
					display: flex;
					align-items: center;
					gap: 6px;
					font-weight: bold;
				}
			}

			.btns {
				display: flex;
				flex-flow: row;
				flex-wrap: wrap;
				gap: 8px;
				margin-top: auto;

				a.btn,
				button {
					max-width: fit-content;
					white-space: nowrap;
					font-size: 14px;
				}

				.other-side {
					display: flex;
					flex-flow: row;
					gap: 8px;

					@media screen and (min-width: 900px) {
						margin-left: auto;
					}
				}
			}
		}
	}

	.page {
		display: flex;
		flex-flow: column;
		align-items: center;
		margin-left: auto;
		margin-right: auto;
		gap: 30px;
		padding: 20px 50px;
		max-width: 1200px;

		@media screen and (max-width: 500px) {
			padding: 20px;
		}
	}
</style>
