<script lang="ts">
	import MessageView from './MessageView.svelte';
</script>

<div class="chat">
	<MessageView />
</div>

<style>
	.chat {
		height: 100%;
		margin-bottom: 4rem;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
		width: 100%;
	}
</style>
