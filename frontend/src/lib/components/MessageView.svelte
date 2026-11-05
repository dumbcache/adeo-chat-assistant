<script lang="ts">
	import { appStore } from '#lib/scripts/stores.svelte.ts';
	import DataTable from '#lib/components/DataTable.svelte';
	import { tick } from 'svelte';

	let messagesContainer: HTMLElement;
	$effect(() => {
		const request = appStore.scrollRequest;
		const messages = appStore.activeMessages;

		void messages.length;
		void request;
		// if (request === 0) return;
		tick().then(() => {
			messagesContainer?.scrollTo({
				top: messagesContainer.scrollHeight,
				behavior: 'instant'
			});
		});
	});
</script>

<section class="messages" bind:this={messagesContainer}>
	<div class="msg-stack">
		{#each appStore.activeMessages as msg (msg.id)}
			<div class="msg-wrapper">
				<p class="msg {msg.role}">{msg.text}</p>
				{#if msg.role === 'assistant' && msg.data?.length}
					<DataTable data={msg.data} />
				{/if}
			</div>
		{/each}
	</div>
</section>

<style>
	.messages {
		width: 100%;
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 2rem;
	}

	.msg-stack {
		min-height: 100%;
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		max-width: 90rem;
		gap: 1rem;
		width: 100%;
		margin-inline: auto;
	}
	.msg-wrapper {
		display: flex;
		flex-flow: column nowrap;
		width: 100%;
		padding: 1rem 0rem;
		gap: 1rem;
	}
	.msg {
		max-width: 75%;
		padding: 1rem 2rem;
		border-radius: 5rem;
		overflow-wrap: anywhere;
	}

	.msg.user {
		align-self: flex-end;
		background: #dcecff;
		color: #172b4d;
		border-bottom-right-radius: 0rem;
	}
	.msg.assistant {
		align-self: flex-start;
		background: #f0f0f0;
		color: #222;
		border-top-left-radius: 0rem;
	}
</style>
