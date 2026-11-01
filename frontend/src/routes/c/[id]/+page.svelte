<script lang="ts">
	import { page } from '$app/state';
	import ChatView from '#lib/components/ChatView.svelte';
	import { appStore } from '#lib/scripts/stores.svelte.ts';

	$effect(() => {
		appStore.activeChatId = page.params.id;
	});

	let id = $derived(page.params.id);
</script>

<ChatView {id} />
