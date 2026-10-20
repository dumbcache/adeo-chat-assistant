<script lang="ts">
	import { page } from '$app/state';
	import ChatView from '#lib/components/ChatView.svelte';

	let id = $derived(page.params.id);
</script>

<ChatView {id} />
