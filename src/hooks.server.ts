import { env } from "$env/dynamic/public";
import { allowInCsp, parseScriptUrl } from "@/lib/util/analytics";
import type { Handle } from "@sveltejs/kit";

const shynetOrigin = parseScriptUrl(env.PUBLIC_SHYNET_SCRIPT_URL)?.origin;

// The Content-Security-Policy is set at build time (kit.csp in
// svelte.config.js), but the analytics host is only known at runtime.
export const handle: Handle = async ({ event, resolve }) => {
	const res = await resolve(event);
	const csp = res.headers.get("content-security-policy");
	if (shynetOrigin && csp) {
		res.headers.set("content-security-policy", allowInCsp(csp, shynetOrigin));
	}
	return res;
};
