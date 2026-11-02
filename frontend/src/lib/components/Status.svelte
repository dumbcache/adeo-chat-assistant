<script lang="ts">
	let { status }: { status: string | undefined } = $props();
</script>

<div class="thinking">
	<div class="bubble" aria-label="Assistant is thinking">
		<span></span>
		<span></span>
		<span></span>
	</div>
	{#if status}
		<span class="status">{status}</span>
	{/if}
</div>

<style>
	.thinking {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 1rem 0;
		color: var(--text-secondary, #888);
		max-width: 90rem;
		margin-inline: auto;
		/* font-size: 1.6rem; */
	}

	.bubble {
		display: flex;
		align-items: center;
		gap: 4px;
		padding: 0.65rem 0.75rem;
		border-radius: 1rem;
		/* background: var(--surface-secondary, #f1f1f1); */
	}

	.bubble span {
		width: 1.6rem;
		height: 1.6rem;
		border-radius: 50%;
		background: #333;
		animation: typing 1.2s infinite ease-in-out;
	}

	.bubble span:nth-child(2) {
		animation-delay: 0.15s;
	}

	.bubble span:nth-child(3) {
		animation-delay: 0.3s;
	}

	@keyframes typing {
		0%,
		60%,
		100% {
			transform: translateY(0);
			opacity: 0.4;
		}
		30% {
			transform: translateY(-5px);
			opacity: 1;
		}
	}
</style>
