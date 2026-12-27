<script lang="ts">
	import { goto } from "$app/navigation";
	import type { AuthResponse, AvailableAuthProviders } from "@/types";
	import { onMount } from "svelte";
	import { notify, unNotify } from "@/lib/util/notify";
	import { noAuthReq } from "@/lib/util/api";
	import { ReqerError } from "@/lib/util/fetch";
	import { resolve } from "$app/paths";

	// Must match MinPasswordLength on the server.
	const MIN_PASSWORD_LENGTH = 12;

	let error: string | undefined = $state();

	onMount(() => {
		if (localStorage.getItem("token")) {
			goto(resolve("/"));
		}

		noAuthReq.get<AvailableAuthProviders>("/auth/available").then((r) => {
			if (r) {
				if (!r.isInSetup) {
					console.log("Server not in setup.. navigating to login page.");
					goto(resolve("/admin"));
				}
			}
		});
	});

	function handleLogin(ev: SubmitEvent) {
		ev.preventDefault();
		const fd = new FormData(ev.target! as HTMLFormElement);
		const user = fd.get("username");
		const pass = fd.get("password");
		const setupToken = fd.get("setupToken");

		if (!user || !pass || !setupToken) {
			error = "Username, Password and Setup Token fields are required";
			return;
		}
		if (String(pass).length < MIN_PASSWORD_LENGTH) {
			error = `Password must be at least ${MIN_PASSWORD_LENGTH} characters`;
			return;
		}

		const nid = notify({ text: "Setting Up Admin User", type: "loading" });
		noAuthReq
			.post<AuthResponse>("/setup/create_admin", {
				username: user,
				password: pass,
				setupToken: String(setupToken).trim(),
			})
			.then((resp) => {
				if (resp.token) {
					console.log("Received token... logging in.");
					localStorage.setItem("token", resp.token);
					goto(resolve("/"));
					notify({ id: nid, text: `Welcome ${user}!`, type: "success" });
				}
			})
			.catch((err) => {
				error = ReqerError.getMsg(err, "Setting up user failed");
				unNotify(nid);
			});
	}
</script>

<svelte:head>
	<title>Set Up DG's List</title>
</svelte:head>

<div>
	<div class="inner">
		<div class="headers">
			<h2>Setup Admin User</h2>
			<h5 class="norm">
				Create the admin account. The setup token is printed in the server log
				when the server starts.
			</h5>
		</div>

		{#if error}
			<span class="error">{error}!</span>
		{/if}

		<form onsubmit={handleLogin}>
			<label for="setupToken">Setup Token</label>
			<input
				type="text"
				id="setupToken"
				name="setupToken"
				placeholder="Setup token from the server log"
				autocomplete="off"
			/>

			<label for="username">Username</label>
			<input type="text" id="username" name="username" placeholder="Username" />

			<label for="password">Password</label>
			<input
				type="password"
				id="password"
				name="password"
				placeholder="Password (at least {MIN_PASSWORD_LENGTH} characters)"
				minlength={MIN_PASSWORD_LENGTH}
			/>

			<div class="login-btns">
				<button type="submit">
					<img class="logo" src="/favicon.svg" alt="" />
					Set Up
				</button>
			</div>
		</form>
	</div>
</div>

<style lang="scss">
	div,
	form {
		display: flex;
		flex-flow: column;
		align-items: center;
		gap: 10px;
		margin: 0 35px;
	}

	.inner,
	form {
		width: 100%;
		max-width: 400px;
	}

	.inner h2 {
		font-weight: normal;
	}

	.headers {
		display: flex;
		flex-flow: column;
		width: 100%;
		gap: 0;
		margin-bottom: 10px;
	}

	label {
		align-self: flex-start;
		font-weight: bold;
	}

	.login-btns {
		display: flex;
		flex-flow: row;
		gap: 10px;
		width: 100%;

		button {
			display: flex;
			flex-flow: row;
			gap: 10px;

			.logo {
				width: 22px;
				height: 22px;
			}
		}
	}

	.error {
		display: flex;
		justify-content: center;
		width: 100%;
		padding: 10px;
		background-color: rgb(221, 48, 48);
		text-transform: capitalize;
		color: white;
	}
</style>
