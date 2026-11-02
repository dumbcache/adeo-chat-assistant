<script lang="ts">
	import { appStore } from '#lib/scripts/stores.svelte.ts';
	import DataTable from '#lib/components/DataTable.svelte';
</script>

<section class="messages">
	<div class="msg-stack">
		{#each appStore.activeMessages as msg (msg.id)}
			<p class="msg {msg.role}">{msg.content.text}</p>
			{#if msg.role === 'assistant' && msg.content.data?.length}
				<DataTable data={msg.content.data} />
			{/if}
		{/each}
	</div>
</section>

<style>
	.messages {
		width: 100%;
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 2rem 0rem;
		margin: 2rem 0rem;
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
