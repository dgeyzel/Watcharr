<!-- A channel's latest videos, played in place like trailers. -->
<script lang="ts">
	import type { MediaChannelVideo } from "@/types";
	import HorizontalList from "../HorizontalList.svelte";
	import Icon from "../Icon.svelte";
	import VideoEmbedModal from "../content/VideoEmbedModal.svelte";
	import { videoEmbed, videoThumbnail } from "./channel";

	interface Props {
		videos: MediaChannelVideo[];
	}

	let { videos }: Props = $props();

	let playing: string | undefined = $state();
</script>

{#if videos.length > 0}
	<HorizontalList title="Latest Videos">
		{#each videos as v (v.id)}
			<li>
				<button class="plain" onclick={() => (playing = v.id)}>
					<span class="thumb">
						<img
							src={videoThumbnail(v.id)}
							alt=""
							loading="lazy"
							referrerpolicy="no-referrer"
						/>
						<span class="play"><Icon i="youtube" wh="100%" /></span>
					</span>
					<b>{v.name}</b>
					{#if v.releaseDate}
						<time datetime={v.releaseDate}>
							{new Date(v.releaseDate).toLocaleDateString()}
						</time>
					{/if}
				</button>
			</li>
		{/each}
	</HorizontalList>
{/if}

{#if playing}
	<VideoEmbedModal
		embed={videoEmbed(playing)}
		closed={() => (playing = undefined)}
	/>
{/if}

<style lang="scss">
	button {
		display: flex;
		flex-flow: column;
		align-items: flex-start;
		gap: 5px;
		width: 240px;
		text-align: left;
		color: $text-color;
	}

	.thumb {
		position: relative;
		width: 100%;
		aspect-ratio: 16 / 9;
		overflow: hidden;
		border-radius: 8px;
		background-color: $accent-color;

		img {
			width: 100%;
			height: 100%;
			object-fit: cover;
			transition: transform 150ms ease;
		}
	}

	.play {
		position: absolute;
		top: 50%;
		left: 50%;
		display: flex;
		width: 52px;
		transform: translate(-50%, -50%);
		opacity: 0;
		transition: opacity 150ms ease;
	}

	button:hover,
	button:focus-visible {
		.play {
			opacity: 1;
		}

		img {
			transform: scale(1.05);
		}
	}

	b {
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
		overflow-wrap: anywhere;
	}

	time {
		font-size: 13px;
		opacity: 0.7;
	}
</style>
