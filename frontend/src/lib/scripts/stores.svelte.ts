import type { Chat, Message, ActionCatalog } from '#lib/types.ts';
import { SvelteMap } from 'svelte/reactivity';

class AppStore {
	activeChatId = $state<string | undefined>(undefined);
	activeMsg = $state<string>('');
	chats = $state<Chat[]>([]);
	messages = new SvelteMap<string, Message[]>();
	catalog = $state<ActionCatalog | undefined>(undefined);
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

	deleteChat(data: Chat) {
		this.refreshChats();
		this.messages.delete(data.id);
	}

	async refreshChats() {
		const response = await fetch('/api/conversations');
		if (!response.ok) {
			throw new Error('Failed to load conversations');
		}
		this.chats = await response.json();
	}

	async refreshCatalog() {
		const response = await fetch('/api/action-catalog');
		if (!response.ok) {
			throw new Error('Failed to load action catalog');
		}
		this.catalog = await response.json();
	}
}

export const appStore = new AppStore();
