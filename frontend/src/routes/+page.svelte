<script lang="ts">
	import { appStore } from '#lib/scripts/stores.svelte.ts';
	import { page } from '$app/state';
	import { onMount } from 'svelte';

	$effect(() => {
		appStore.activeChatId = page.params.id || '';
	});

	onMount(() => {
		appStore.refreshCatalog();
	});

	function handleSuggestion(prompt: string) {
		appStore.activeMsg = prompt;
	}
</script>

<div class="home">
	<h1>Hey there👋</h1>
	{#if appStore.catalog}
		<p>I can help you with below.</p>
		<section class="card-wrapper">
			{#each Object.entries(appStore.catalog) as [module, suggestions] (module)}
				<div class="card">
					<h3 class="title">{module}</h3>
					<section class="suggestions">
						{#each suggestions as suggestion (suggestion.label)}
							<button
								onclick={() => {
									handleSuggestion(suggestion.prompt);
								}}
							>
								{suggestion.label}
							</button>
						{/each}
					</section>
				</div>
			{/each}
		</section>
	{/if}
</div>

<style>
	h1,
	p {
		margin-inline: auto;
		padding: 0rem 5rem 5rem 5rem;
		font-size: 5rem;
	}

	h1 {
		/* font-family: var(--font-lato); */
		padding-bottom: 3rem;
	}
	.home {
		overflow-y: auto;
		position: relative;
		height: 100%;
		margin: 2rem 0rem;
		/* padding: 2rem 0rem; */
		min-height: 0;
		min-width: 0;
		max-width: 90rem;
		align-self: center;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
		width: 100%;
	}
	.card-wrapper {
		display: flex;
		flex-flow: row wrap;
		gap: 5rem;
		justify-content: center;
	}
	.card {
		background-color: #f4f4f4;
		width: 40rem;
		border-radius: 1rem;
		overflow: hidden;
		height: fit-content;
	}
	.title {
		padding: 1rem;
	}
	.suggestions {
		display: flex;
		flex-flow: column;
		gap: 0.1rem;
		justify-content: flex-start;
	}

	button {
		border: none;
		padding: 1rem;
		text-align: left;
		cursor: pointer;
	}
</style>
