<script lang="ts">
	import ArrowIcon from '#lib/assets/arrow.svg?raw';
	import StopIcon from '#lib/assets/stop.svg?raw';
	import Status from '#lib/components/Status.svelte';
	import { handleChat, type ChatEvent } from '#lib/scripts/sse.svelte.ts';
	import { appStore } from '#lib/scripts/stores.svelte.ts';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { tick } from 'svelte';

	let msg = $state('');
	let errorMsg = $state<string | undefined>('');
	let statusMsg = $state<string | undefined>('');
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

	function onCreate(event: ChatEvent) {
		appStore.addChat({ id: event.chatId, title: event.text });
		appStore.activeChatId = event.chatId;

		goto(resolve('/c/[id]', { id: event.chatId! }));
	}
	function onStart(event: ChatEvent) {
		appStore.addMessage(event.chatId, {
			id: event.messageId,
			role: event.role,
			text: event.text,
			data: event.data
		});
		appStore.requestScrollToBottom();
		msg = '';
	}
	function onError(event: ChatEvent) {
		appStore.addMessage(event.chatId, {
			id: event.messageId,
			role: event.role,
			text: event.text,
			data: event.data
		});
		appStore.requestScrollToBottom();
		msg = '';
		isSending = false;
	}
	async function onComplete() {
		msg = '';
		isSending = false;

		await tick();
		textarea?.focus();
	}

	function onStatus(event: ChatEvent) {
		statusMsg = event.text;
	}

	function onResponse(event: ChatEvent) {
		appStore.addMessage(event.chatId, {
			id: event.messageId,
			role: event.role,
			text: event.text,
			data: event.data
		});
		appStore.requestScrollToBottom();
	}

	async function onSubmitHandler(e: Event) {
		e.preventDefault();
		let m = msg.trim();
		msg = '';
		errorMsg = '';

		if (isSending) return;
		if (m.trim() === '') {
			errorMsg = 'Message cannot be empty';
			return;
		}
		isSending = true;
		const controller = new AbortController();
		abortController = controller;
		try {
			// await handler(m, controller.signal);
			await handleChat(controller.signal, appStore.activeChatId, m, {
				onCreate,
				onStart,
				onStatus,
				onError,
				onResponse,
				onComplete
			});
		} catch (error) {
			if (error instanceof Error) {
				if (error.name === 'AbortError') return;
				errorMsg = error.message;
			} else {
				errorMsg = String(error);
			}
		} finally {
			isSending = false;
			abortController = undefined;
		}
	}
	function cancelHandler() {
		abortController?.abort();
	}

	function onKeyDown(e) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			if (!isSending) {
				e.currentTarget.form?.requestSubmit();
			}
		}
	}
</script>

<section class="compose-wrapper">
	{#if isSending}
		<Status status={statusMsg} />
	{/if}
	{#if errorMsg}
		<p class="error">{errorMsg}</p>
	{/if}
	<form class="compose" onsubmit={onSubmitHandler}>
		<textarea
			name=""
			rows="1"
			id=""
			class="input"
			placeholder="What you need?"
			oninput={resizeTextarea}
			onkeydown={onKeyDown}
			disabled={isSending}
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

	.error {
		color: red;
		margin-inline: auto;
		max-width: 90rem;
		padding: 1rem 1.5rem;
	}
	.compose {
		border: 1px solid #aaa;
		display: flex;
		gap: 1rem;
		width: 100%;
		align-items: center;
		border-radius: 5rem;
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
