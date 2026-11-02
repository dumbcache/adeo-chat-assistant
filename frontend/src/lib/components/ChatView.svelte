<script lang="ts">
	import Compose from '#lib/components/Compose.svelte';
	import MessageView from './MessageView.svelte';
	import { appStore } from '#lib/scripts/stores.svelte.ts';

	let errorMsg = $state('');

	async function handleSubmit(msg: string, signal: AbortSignal) {
		appStore.addMessage({
			id: crypto.randomUUID(),
			role: 'user',
			content: {
				text: msg
			}
		});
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
			console.log(data);
			appStore.addMessage({
				id: crypto.randomUUID(),
				role: 'assistant',
				content: await JSON.parse(data.reply)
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

<div class="chat">
	<MessageView />

	{#if errorMsg}
		<p class="error">{errorMsg}</p>
	{/if}
	<Compose {sendError} handler={handleSubmit} />
</div>

<style>
	.chat {
		height: 100%;
		padding: 2rem 1rem 1rem 1rem;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
		width: 100%;
	}

	.error {
		padding: 1rem 0rem;
		color: red;
	}
</style>
