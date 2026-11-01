<script lang="ts">
	import type { Message } from '#lib/types.ts';
	import Compose from '#lib/components/Compose.svelte';
	import MessageView from './MessageView.svelte';
	import { appStore } from '#lib/scripts/stores.svelte.ts';

	let errorMsg = $state('');
	let msgs = $state<Message[]>([]);

	async function handleSubmit(msg: string, signal: AbortSignal) {
		msgs.push({ id: crypto.randomUUID(), role: 'user', content: msg });

		try {
			const res = await fetch('/api/chat', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					message: msg.trim()
				}),
				signal: signal
			});
			if (!res.ok) {
				throw new Error('Error while talking to server');
			}
			const data = await res.json();
			appStore.addMessage({
				id: crypto.randomUUID(),
				role: 'assistant',
				content: data.reply
			});
		} catch (error) {
			if (error instanceof Error && error.name === 'AbortError') {
				throw new Error('Request cancelled', { cause: error });
			}

			throw error;
		}
	}

	function sendError(msg: string) {
		errorMsg = msg;
	}
</script>

<section class="chat">
	<MessageView />

	{#if errorMsg}
		<p class="error">{errorMsg}</p>
	{/if}
	<Compose {sendError} handler={handleSubmit} />
</section>

<style>
	.chat {
		height: 100%;
		padding: 2rem 1rem 1rem 1rem;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
		max-width: 90rem;
		width: 100%;
		align-self: center;
	}

	.error {
		padding: 1rem 0rem;
		color: red;
	}
</style>
