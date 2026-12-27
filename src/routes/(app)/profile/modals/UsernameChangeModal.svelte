<script lang="ts">
	import Modal from "@/lib/Modal.svelte";
	import { changeUsername } from "$lib/util/api";

	interface Props {
		userName: string | undefined;
		onClose: () => void;
	}

	let { userName, onClose }: Props = $props();

	let newUsername = $state("");
	let password = $state("");
	let error: string | undefined = $state();
	let submitting = $state(false);

	function handleSubmit(ev: SubmitEvent) {
		ev.preventDefault();
		const name = newUsername.trim();
		if (!name) {
			error = "Enter a new username";
			return;
		}
		if (!password) {
			error = "Enter your current password";
			return;
		}
		error = undefined;
		submitting = true;
		changeUsername(password, name, (errMsg) => {
			submitting = false;
			if (errMsg) {
				error = errMsg;
				return;
			}
			onClose();
		});
	}
</script>

<Modal
	title="Change Username"
	desc="You sign in with this name, and visitors see it on your public pages. Current username: {userName}"
	{onClose}
>
	{#if error}
		<span class="error">{error}!</span>
	{/if}
	<form onsubmit={handleSubmit}>
		<div class="form-input-container">
			<div class="form-input">
				<label for="new-username">New Username</label>
				<input
					type="text"
					id="new-username"
					name="username"
					placeholder={userName ?? "New username"}
					autocomplete="username"
					maxlength="64"
					bind:value={newUsername}
				/>
			</div>
			<div class="form-input">
				<label for="username-current-password">Current Password</label>
				<input
					type="password"
					id="username-current-password"
					name="current-password"
					placeholder="Current password"
					autocomplete="current-password"
					bind:value={password}
				/>
			</div>
			<button type="submit" disabled={submitting}>Change Username</button>
		</div>
	</form>
</Modal>

<style lang="scss">
	.error {
		position: sticky;
		top: 0;
		display: flex;
		justify-content: center;
		width: 100%;
		padding: 10px;
		background-color: rgb(221, 48, 48);
		text-transform: capitalize;
		color: white;
		margin-bottom: 15px;
	}

	.form-input-container {
		display: flex;
		flex-flow: column;
		gap: 20px;
		margin: 0 15px;
	}

	.form-input-container > button {
		margin-left: auto;
		width: max-content;
	}
</style>
