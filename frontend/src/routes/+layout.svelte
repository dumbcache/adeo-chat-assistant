<script lang="ts">
	import './app.css';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';
	import Sidebar from '#lib/components/Sidebar.svelte';
	import Compose from '#lib/components/Compose.svelte';
	import Header from '#lib/components/Header.svelte';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="app">
	<Header />

	<div class="body">
		<Sidebar />

		<main class="content">
			{@render children()}
			<Compose />
		</main>
	</div>
</div>

<style>
	.app {
		height: 100dvh;
		display: flex;
		flex-flow: column nowrap;
	}
	.body {
		display: flex;
		flex: 1;
		min-height: 0;
		position: relative;
	}

	.content {
		width: 100%;
		height: 100%;
		padding: 0rem 1rem 2rem 1rem;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-direction: column;
		align-items: stretch;
	}
	@media (max-width: 600px) {
	}
</style>
