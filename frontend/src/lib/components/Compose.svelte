<script lang="ts">
	import ArrowIcon from '#lib/assets/arrow.svg?raw';
	import StopIcon from '#lib/assets/stop.svg?raw';
	let {
		handler,
		sendError
	}: {
		handler: (msg: string, signal: AbortSignal) => Promise<void>;
		sendError: (msg: string) => void;
	} = $props();
	let msg = $state('');
	let isSending = $state(false);
	let abortController: AbortController | undefined;

	let textarea: HTMLTextAreaElement;

	function resizeTextarea() {
		if (!textarea) return;

		textarea.style.height = 'auto';

		const styles = getComputedStyle(textarea);
		const lineHeight = parseFloat(styles.lineHeight);
		const maxHeight = lineHeight * 10;

		textarea.style.height = `${Math.min(textarea.scrollHeight, maxHeight)}px`;
		textarea.style.overflowY = textarea.scrollHeight > maxHeight ? 'auto' : 'hidden';
	}

	async function onSubmitHandler(e: Event) {
		e.preventDefault();
		let m = msg.trim();
		msg = '';
		sendError('');

		if (isSending) return;
		if (m.trim() === '') {
			sendError('Message cannot be empty');
			return;
		}
		isSending = true;
		const controller = new AbortController();
		abortController = controller;
		try {
			await handler(m, controller.signal);
		} catch (error) {
			if (error instanceof Error) {
				sendError(error.message);
			} else {
				sendError(String(error));
			}
		} finally {
			isSending = false;
			abortController = undefined;
		}
	}
	function cancelHandler() {
		abortController?.abort();
	}
</script>

<section class="compose-wrapper">
	<form class="compose" onsubmit={onSubmitHandler}>
		<textarea
			name=""
			rows="1"
			id=""
			class="input"
			placeholder="What you need?"
			oninput={resizeTextarea}
			bind:value={msg}
			bind:this={textarea}></textarea>

		{#if isSending}
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<button type="button" class="btn cancel" onclick={cancelHandler}>{@html StopIcon}</button>
		{:else}
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<button type="submit" class="btn send">{@html ArrowIcon}</button>
		{/if}
	</form>
</section>

<style>
	.compose-wrapper {
		width: 100%;
	}

	.compose {
		border: 1px solid #aaa;
		display: flex;
		gap: 1rem;
		width: 100%;
		align-items: center;
		border-radius: 2.5rem;
		overflow: hidden;
		max-width: 90rem;
		margin-inline: auto;
	}

	.input {
		flex: 1;
		min-width: 0;
		max-height: none;
		resize: none;
		border: none;
		padding: 1rem 2rem;
		line-height: 2.5rem;
		outline: none;
		background: transparent;
	}

	.btn {
		padding: 0.5rem;
		width: 7rem;
		background: none;
		border: none;
		cursor: pointer;
		align-self: flex-end;
	}
</style>
