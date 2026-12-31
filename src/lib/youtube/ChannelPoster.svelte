<!-- A poster for a YouTube channel. Channels only have a square avatar, so
  this puts it on a card with the proportions of a movie poster. Fills its
  container's width. YouTube's image host randomly refuses requests
  that say which site they come from, hence no-referrer. -->
<script lang="ts">
	import Icon from "../Icon.svelte";

	interface Props {
		src: string;
		name?: string;
		onload?: () => void;
		onerror?: () => void;
	}

	let { src, name, onload, onerror }: Props = $props();
</script>

<div class="channel-poster" aria-hidden="true">
	<img class="bg" {src} alt="" loading="lazy" referrerpolicy="no-referrer" />
	<img
		class="avatar"
		{src}
		alt=""
		loading="lazy"
		referrerpolicy="no-referrer"
		{onload}
		{onerror}
	/>
	{#if name}
		<b>{name}</b>
	{/if}
	<span class="mark"><Icon i="youtube" wh="100%" /></span>
</div>

<style lang="scss">
	.channel-poster {
		/* Sizes below are relative to the poster's width (cqw), it's used in
		   lists and on the channel's page. */
		container-type: inline-size;
		position: relative;
		display: flex;
		flex-flow: column;
		align-items: center;
		width: 100%;
		aspect-ratio: 170000/256367;
		overflow: hidden;
		background-color: #1c1919;

		.bg {
			position: absolute;
			inset: 0;
			width: 100%;
			height: 100%;
			object-fit: cover;
			transform: scale(1.5);
			filter: blur(18px) brightness(0.5) saturate(1.3);
		}

		.avatar {
			position: relative;
			width: 68cqw;
			height: 68cqw;
			margin-top: 28cqw;
			object-fit: cover;
			border-radius: 50%;
			border: 1.8cqw solid rgba(255, 255, 255, 0.9);
			box-shadow: 0 3cqw 9cqw rgba(0, 0, 0, 0.55);
		}

		b {
			position: relative;
			display: -webkit-box;
			-webkit-line-clamp: 2;
			line-clamp: 2;
			-webkit-box-orient: vertical;
			overflow: hidden;
			max-width: 88cqw;
			margin-top: 6cqw;
			font-size: 9cqw;
			line-height: 1.2;
			text-align: center;
			overflow-wrap: anywhere;
			color: white;
			text-shadow: 0 1px 4px rgba(0, 0, 0, 0.8);
		}

		.mark {
			position: absolute;
			top: 5cqw;
			right: 5cqw;
			display: flex;
			width: 17cqw;
		}
	}
</style>
