<script lang="ts">
	import './app.css';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="app">
	<aside class="sidebar">
		<header>ADEO Assist</header>
		<section></section>
	</aside>

	<main class="content">
		{@render children()}
	</main>
</div>

<style>
	.app {
		height: 100dvh;
		display: grid;
		grid-template-columns: 25rem minmax(0, 1fr);
	}

	.sidebar {
		padding: 1rem;
		display: flex;
		flex-flow: column nowrap;
	}

	.content {
		padding: 1rem;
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

		.sidebar {
			display: none;
		}
	}
</style>
