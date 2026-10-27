<script lang="ts">
	import ArrowIcon from '#lib/assets/arrow.svg?raw';
	import StopIcon from '#lib/assets/stop.svg?raw';
	import type { EventHandler } from 'svelte/elements';

	let { handle, cancel }: { handle: EventHandler; cancel: EventHandler } = $props();
	let msg = $state('');
	let isSending = false;
</script>

<form class="compose" onsubmit={handle}>
	<textarea name="" rows="1" id="" class="input" placeholder="What you need?" bind:value={msg}
	></textarea>

	{#if isSending}
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		<button class="btn cancel" onclick={cancel}>{@html StopIcon}</button>
	{:else}
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		<button type="submit" class="btn send">{@html ArrowIcon}</button>
	{/if}
</form>

<style>
	.input {
		flex: 1;
		min-width: 0;
		background-color: #eee;
		/* border: none; */
		padding: 5rem 2rem;
		outline: none;
		border-radius: 2.5rem;
	}
</style>
