<script lang="ts">
	import type { Message } from '#lib/types.ts';
	import ArrowIcon from '#lib/assets/arrow.svg?raw';
	import StopIcon from '#lib/assets/stop.svg?raw';
	import Compose from '#lib/components/Compose.svelte';

	let { id }: { id?: string } = $props();

	let msg = $state('');
	let errorMsg = $state('');
	let msgs = $state<Message[]>([]);
	let isSending = $state(false);
	let abortController: AbortController | undefined;

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (isSending) return;
		if (msg.trim() === '') {
			console.log('empty string');
			return;
		}
		msgs.push({ id: crypto.randomUUID(), role: 'user', content: msg });
		isSending = true;
		errorMsg = '';
		const controller = new AbortController();
		abortController = controller;
		try {
			const res = await fetch('/api/chat', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					message: msg.trim()
				}),
				signal: abortController?.signal
			});
			if (res.status !== 200) {
				errorMsg = 'Error while talking to server';
				return;
			}
			const data = await res.json();
			msgs.push({
				id: crypto.randomUUID(),
				role: 'assistant',
				content: data.reply
			});
		} catch (error) {
			if (error instanceof Error && error.name === 'AbortError') {
				console.log('Request cancelled');
			} else {
				errorMsg = 'Error while talking to server';
				console.error(error);
			}
		} finally {
			msg = '';
			isSending = false;
			abortController = undefined;
		}
	}

	function cancelRequest() {
		abortController?.abort();
	}
</script>

<section class="chat">
	<header>{id}</header>
	<section class="messages">
		<div class="msg-stack">
			{#each msgs as msg (msg.id)}
				<p class="msg {msg.role}">{msg.content}</p>
			{/each}
		</div>
	</section>
	{#if errorMsg}
		<p class="error">{errorMsg}</p>
	{/if}
	<!-- 
	<form class="compose" onsubmit={handleSubmit}>
		<textarea name="" id="" class="input" placeholder="What you need?" bind:value={msg}></textarea>
		
		{#if isSending}
		<button class="btn cancel" onclick={cancelRequest}>{@html StopIcon}</button>
		{:else}
		<button type="submit" class="btn send">{@html ArrowIcon}</button>
		{/if}
	</form>
-->
	<Compose cancel={cancelRequest} handle={handleSubmit} />
</section>

<style>
	header {
		width: 100%;
	}

	.chat {
		height: 100%;
		padding: 1rem;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
	}

	.messages {
		width: 100%;
		flex: 1;
		min-height: 0;
		overflow-y: auto;
	}

	.msg-stack {
		min-height: 100%;
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: 1rem;
	}
	.msg {
		max-width: 75%;
		padding: 1rem 1.2rem;
		border-radius: 1.2rem;
		overflow-wrap: anywhere;
	}

	.msg.user {
		align-self: flex-end;
		background: #dcecff;
		color: #172b4d;
	}
	.msg.assistant {
		align-self: flex-start;
		background: #f0f0f0;
		color: #222;
	}

	.compose {
		padding: 1rem 0rem;
		width: 100%;
		display: flex;
		gap: 1rem;
		align-items: center;
	}

	.input {
		flex: 1;
		min-width: 0;
		background-color: #eee;
		/* border: none; */
		padding: 5rem 2rem;
		outline: none;
		border-radius: 2.5rem;
	}

	.btn {
		padding: 0.5rem;
		width: 7rem;
		background: none;
		border: none;
		cursor: pointer;
	}
</style>
