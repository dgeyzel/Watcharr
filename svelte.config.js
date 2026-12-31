import adapter from "@sveltejs/adapter-node";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import { sveltePreprocess } from "svelte-preprocess";

// `vite dev` (npm run dev): the UI there calls the api on :3080, a different
// origin (src/lib/util/api.ts). Production builds never allow it.
const isDevServer = process.argv.includes("dev");

/** @type {import('@sveltejs/kit').Config} */
const config = {
	// Consult https://kit.svelte.dev/docs/integrations#preprocessors
	// for more information about preprocessors
	preprocess: [
		sveltePreprocess({
			scss: {
				// Only prepend partials that we want access to everywhere
				// by default. They can't have css otherwise our css output
				// will be bloated. Global styles can be in our `norm.scss` file
				// which is imported (`@use`d) in our root `+layout.svelte` file.
				prependData:
					`@use "./src/styles/_vars.scss" as *;` +
					`@use "./src/styles/_mixins.scss" as *;`,
			},
		}),
		vitePreprocess(),
	],

	kit: {
		adapter: adapter(),

		alias: {
			"@": "src",
		},

		// Content-Security-Policy for every page. SvelteKit adds a nonce (or
		// hash) for its own inline scripts, so no other script can run.
		// Styles need 'unsafe-inline': Svelte transitions and style
		// attributes are inline.
		// src/hooks.server.ts adds the web analytics host at runtime.
		csp: {
			mode: "auto",
			directives: {
				"default-src": ["self"],
				"script-src": ["self"],
				"style-src": ["self", "unsafe-inline"],
				"img-src": [
					"self",
					"data:",
					"blob:",
					"https://image.tmdb.org",
					"https://www.themoviedb.org",
					// YouTube channel avatars and banners, video thumbnails.
					"https://yt3.googleusercontent.com",
					"https://yt3.ggpht.com",
					"https://i.ytimg.com",
				],
				"font-src": ["self"],
				// Any host on :3080, so the dev UI also works when opened by
				// LAN address (e.g. from a phone).
				"connect-src": isDevServer ? ["self", "http://*:3080"] : ["self"],
				// Trailers and YouTube channel videos.
				"frame-src": ["https://www.youtube-nocookie.com"],
				"object-src": ["none"],
				"base-uri": ["self"],
				"form-action": ["self"],
				"frame-ancestors": ["none"],
			},
		},

		typescript: {
			// Include the test tooling so it is type checked and linted too.
			config: (tsconfig) => {
				tsconfig.include.push(
					"../e2e/**/*.ts",
					"../playwright.config.ts",
					"../vitest.config.ts",
				);
				return tsconfig;
			},
		},
	},
};

export default config;
