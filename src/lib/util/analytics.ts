// Optional Shynet web analytics (https://github.com/milesmcc/shynet).
// Off unless PUBLIC_SHYNET_SCRIPT_URL is set. See "Web analytics" in README.md.

declare global {
	interface Window {
		// Defined by the Shynet script. It only has `dnt` when the visitor's
		// browser asks not to be tracked.
		Shynet?: {
			idempotency?: string | null;
			heartbeatTaskId?: number | null;
			newPageLoad?: () => void;
		};
	}
}

/**
 * Parse the configured script url. Undefined when it's not set or not usable.
 */
export function parseScriptUrl(raw: string | undefined): URL | undefined {
	if (!raw?.trim()) return;
	try {
		const url = new URL(raw.trim());
		if (url.protocol === "https:" || url.protocol === "http:") return url;
	} catch {
		// Reported below.
	}
	console.warn("PUBLIC_SHYNET_SCRIPT_URL is not a valid url, ignoring it.");
}

/**
 * Add an origin to the script-src and connect-src of a
 * Content-Security-Policy, so the Shynet script can load and report back.
 */
export function allowInCsp(csp: string, origin: string): string {
	return csp.replace(/(^|;\s*)(script-src|connect-src) [^;]*/g, `$& ${origin}`);
}

let script: HTMLScriptElement | undefined;

/**
 * Count a view of the current page. The first call loads the Shynet script.
 * The signed in admin is never counted.
 */
export function trackPageView(rawScriptUrl: string | undefined) {
	const url = parseScriptUrl(rawScriptUrl);
	if (!url) return;
	if (localStorage.getItem("token")) {
		// Signed in since the script was loaded, stop its heartbeat.
		clearInterval(window.Shynet?.heartbeatTaskId ?? undefined);
		return;
	}
	if (script) {
		window.Shynet?.newPageLoad?.();
		return;
	}
	script = document.createElement("script");
	script.src = url.href;
	script.onload = () => {
		// Shynet counts the first page on the window's load event. Do it here
		// if that event had already fired when the script arrived.
		if (document.readyState === "complete" && !window.Shynet?.idempotency) {
			window.Shynet?.newPageLoad?.();
		}
	};
	document.head.append(script);
}
