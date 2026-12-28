<script lang="ts">
	import Footer from "@/lib/Footer.svelte";
	import Notifications from "@/lib/Notifications.svelte";
	import { afterNavigate } from "$app/navigation";
	import { env } from "$env/dynamic/public";
	import { trackPageView } from "@/lib/util/analytics";
	import { onMount } from "svelte";
	import { pwaInfo } from "virtual:pwa-info";

	interface Props {
		children?: import("svelte").Snippet;
	}

	let { children }: Props = $props();

	function resetTooltipPos() {
		const t = document.getElementById("tooltip");
		if (t) {
			t.style.top = "0";
			t.style.left = "0";
		}
	}

	afterNavigate(({ from, to, type }) => {
		// Not for query only changes, such as typing in search.
		if (type === "enter" || from?.url.pathname !== to?.url.pathname) {
			trackPageView(env.PUBLIC_SHYNET_SCRIPT_URL);
		}
	});

	onMount(() => {
		window.addEventListener("resize", resetTooltipPos);

		return () => {
			window.removeEventListener("resize", resetTooltipPos);
		};
	});
</script>

<svelte:head>
	{#if pwaInfo?.webManifest?.linkTag}
		<!-- eslint-disable-next-line -->
		{@html pwaInfo.webManifest.linkTag}
	{/if}
</svelte:head>

<div id="tooltip"></div>

<Notifications />

{@render children?.()}

<Footer />

<style lang="scss">
	@use "../styles/norm.scss";
</style>
