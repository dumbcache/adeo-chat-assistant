import type { Chat, Message } from '#lib/types.ts';
import { SvelteMap } from 'svelte/reactivity';

class AppStore {
	activeChatId = $state<string | undefined>(undefined);
	chats = $state<Chat[]>();
	messages = new SvelteMap<string, Message[]>();

	get activeMessages(): Message[] {
		if (!this.activeChatId) return [];
		return this.messages.get(this.activeChatId) ?? [];
	}

	addMessage(message: Message) {
		if (!this.activeChatId) return;
		const messages = this.messages.get(this.activeChatId) ?? [];
		this.messages.set(this.activeChatId, [...messages, message]);
	}
}

export const appStore = new AppStore();

appStore.chats = [{ id: 'chat-1', title: 'Leave balance inquiry' }];

appStore.activeChatId = 'chat-1';
