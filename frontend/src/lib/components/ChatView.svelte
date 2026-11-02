<script lang="ts">
	import MessageView from './MessageView.svelte';
</script>

<div class="chat">
	<MessageView />
</div>

<style>
	.chat {
		height: 100%;
		margin: 2rem 0rem;
		padding: 2rem 0rem;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
		width: 100%;
	}
</style>
