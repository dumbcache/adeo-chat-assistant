<script lang="ts">
	import { appStore } from '#lib/scripts/stores.svelte.ts';
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	
	 onMount(async () => {
        try {
            await appStore.refreshChats()
        } catch (error) {
            console.error('Error loading conversations:', error);
        }
    });


</script>

<aside class="sidebar">
	<header>
		<h2 class="title">
			<a href={resolve('/')}> Bot Assist </a>
		</h2>
	</header>
	<section>
		<ul>
			{#each appStore.chats as chat (chat.id)}
				<li>
					<a
						href={resolve('/c/[id]', { id: chat.id })}
						class:active={appStore.activeChatId === chat.id}
					>
						{chat.title}
					</a>
				</li>
			{/each}
		</ul>
	</section>
</aside>

<style>
	.title {
		padding: 0rem 0.75rem 2rem 0.75rem;
	}

	.sidebar {
		padding: 1rem;
		display: flex;
		flex-flow: column nowrap;
		border-right: 1px solid #aaa;
	}
	ul {
		list-style: none;
		display: flex;
		flex-flow: column nowrap;
		gap: 0.5rem;
	}

	li a {
		display: block;
		padding: 0.75rem;
		border-radius: 0.5rem;
		text-decoration: none;
		color: inherit;
		transition: background-color 150ms ease;
	}

	li a:hover {
		background-color: #e5e7eb;
	}

	li a.active {
		background-color: #dbeafe;
		color: #1d4ed8;
		font-weight: 600;
	}

	li a.active:hover {
		background-color: #bfdbfe;
	}

	@media (max-width: 600px) {
		.sidebar {
			display: none;
		}
	}
</style>
