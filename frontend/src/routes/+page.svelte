<script lang="ts">
	import ChatView from '#lib/components/ChatView.svelte';
	import { appStore } from '#lib/scripts/stores.svelte.ts';
	import { page } from '$app/state';

	$effect(() => {
		appStore.activeChatId = page.params.id || '';
	});
</script>

<ChatView />
