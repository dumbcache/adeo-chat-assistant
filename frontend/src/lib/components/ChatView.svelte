<script lang="ts">
	import type { Message } from '#lib/types.ts';

	let { id }: { id?: string } = $props();

	let msg = $state('');
	let errorMsg = $state('');
	let msgs = $state<Message[]>([]);
	let isSending = $state(false);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (isSending) return;
		if (msg.trim() === '') {
			console.log('empty string');
			return;
		}
		msgs.push({ id: crypto.randomUUID(), role: 'user', content: msg });
		isSending = true;
		errorMsg = '';
		try {
			const res = await fetch('/api/chat', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					message: msg.trim()
				})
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
			errorMsg = 'Error while talking to server';
			console.log(error);
		} finally {
			msg = '';
			isSending = false;
		}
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
	<form class="compose" onsubmit={handleSubmit}>
		<input type="text" placeholder="what you need?" bind:value={msg} />
		<button>send</button>
	</form>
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
	}

	.compose input {
		flex: 1;
		min-width: 0;
	}

	.compose button {
		padding: 0.5rem;
		width: 7rem;
	}
</style>
