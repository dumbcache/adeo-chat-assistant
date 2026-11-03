import type { Chat, Message } from '#lib/types.ts';
import { SvelteMap } from 'svelte/reactivity';

class AppStore {
	activeChatId = $state<string | undefined>(undefined);
	chats = $state<Chat[]>([]);
	messages = new SvelteMap<string, Message[]>();
	scrollRequest = $state(0);

	requestScrollToBottom() {
		this.scrollRequest++;
	}

	get activeMessages(): Message[] {
		if (!this.activeChatId) return [];
		return this.messages.get(this.activeChatId) ?? [];
	}

	addMessage(chatId: string | undefined, data: Message) {
		if (!chatId) return;
		const messages = this.messages.get(chatId) ?? [];
		this.messages.set(chatId, [...messages, data]);
	}
	addChat(data: Chat) {
		this.chats = [data, ...this.chats];
	}

	async refreshChats() {
		const response = await fetch('/api/conversations');
		if (!response.ok) {
			throw new Error('Failed to load conversations');
		}
		appStore.chats = await response.json();
	}
}

export const appStore = new AppStore();
