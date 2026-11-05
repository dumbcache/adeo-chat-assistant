<script lang="ts">
	import { appStore } from '#lib/scripts/stores.svelte.ts';
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import HomeIcon from '#lib/assets/home.svg?raw';
	import ChatIcon from '#lib/assets/chat.svg?raw';
	import ProfileIcon from '#lib/assets/profile.svg?raw';
	import DeleteIcon from '#lib/assets/delete.svg?raw';
	import type { Chat } from '#lib/types.ts';

	let listVisible = $state(false);
	onMount(async () => {
		try {
			await appStore.refreshChats();
		} catch (error) {
			console.error('Error loading conversations:', error);
		}
	});

	async function onDelete(chat: Chat) {
		const consent = window.confirm('confirm deletion');
		if (consent) {
			const res = await fetch('/api/conversations/' + chat.id, { method: 'DELETE' });
			if (res.ok) {
				if (chat.id === appStore.activeChatId) {
					await goto(resolve('/'));
				}
				appStore.refreshChats();
				appStore.deleteChat(chat);
			}
		}
	}
</script>

<aside class="sidebar" class:expanded={listVisible}>
	<section class="tools">
		<button
			class="btn"
			onclick={() => {
				goto(resolve('/'));
			}}>{@html HomeIcon}</button
		>
		<button class="btn" onclick={() => (listVisible = !listVisible)}>{@html ChatIcon}</button>
		<button class="btn">{@html ProfileIcon}</button>
	</section>

	{#if listVisible}
		<section class="list">
			<p class="tip">- Chats -</p>
			<ul>
				{#each appStore.chats as chat (chat.id)}
					<li>
						<a
							href={resolve('/c/[id]', { id: chat.id })}
							class:active={appStore.activeChatId === chat.id}
						>
							{chat.title}
						</a>
						<button class="btn" onclick={() => onDelete(chat)}>{@html DeleteIcon}</button>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</aside>

<style>
	.sidebar {
		display: flex;
		max-width: 35rem;
		align-items: center;
		gap: 1rem;
	}
	.expanded {
		width: 100%;
	}

	.tools {
		display: flex;
		flex-flow: column;
		gap: 1rem;
		padding-left: 2rem;
	}

	.btn {
		width: 5rem;
		background: none;
		border: none;
	}

	.list {
		position: relative;
		flex: 1;
		max-height: 50rem;
		border: 1px solid #aaa;
		background-color: #f4f4f4;
		border-radius: 1rem;
		overflow-y: auto;
	}
	.tip {
		position: sticky;
		top: 0;
		left: 0;
		padding: 0.5rem 0.75rem;
		font-size: 1.4rem;
		color: #666;
		background-color: #fff;
	}
	ul {
		list-style: none;
		display: flex;
		flex-flow: column nowrap;
		gap: 0.1rem;
		min-height: 30rem;
		/* height: 80rem; */
	}

	li {
		position: relative;
	}

	li .btn {
		visibility: hidden;
		position: absolute;
		top: 50%;
		right: 0;
		transform: translate(0%, -50%);
		width: 3rem;
	}

	li:hover .btn {
		visibility: unset;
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
		.btn {
			width: 3rem;
		}
		.sidebar {
			/* display: none; */
			position: fixed;
			z-index: 1000;
			top: 50%;
			transform: translate(0%, -50%);
		}
		.tools {
			padding: 1rem 0.5rem;
			background-color: #fff5;
			border-top-right-radius: 1rem;
			border: 1px solid #aaa;
			border-bottom-right-radius: 1rem;
			backdrop-filter: blur(1px);
			-webkit-backdrop-filter: blur(1px);
		}
	}
</style>
