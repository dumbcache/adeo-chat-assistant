<script lang="ts">
	import './app.css';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';
	import Sidebar from '#lib/components/Sidebar.svelte';
	import Compose from '#lib/components/Compose.svelte';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="app">
	<Sidebar />

	<main class="content">
		{@render children()}
		<Compose />
	</main>
</div>

<style>
	.app {
		height: 100dvh;
		display: grid;
		grid-template-columns: 30rem minmax(0, 1fr);
	}

	.content {
		padding: 2rem 1rem;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
	}
	@media (max-width: 600px) {
		.app {
			grid-template-columns: 1fr;
		}
	}
</style>
