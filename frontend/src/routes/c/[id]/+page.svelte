<script lang="ts">
    import { page } from '$app/state';
    import ChatView from '#lib/components/ChatView.svelte';
    import { appStore } from '#lib/scripts/stores.svelte.ts';

    const loadingChats = new Set<string>();

    async function loadMessages(chatId: string) {
        if (appStore.messages.has(chatId) || loadingChats.has(chatId)) {
            return;
        }

        loadingChats.add(chatId);

        try {
            const response = await fetch(
                `/api/conversations/${chatId}/messages`
            );

            if (!response.ok) {
                throw new Error('Failed to load messages');
            }

            const messages = await response.json();

            appStore.messages.set(chatId, messages);
        } catch (error) {
            console.error('Error loading messages:', error);
        } finally {
            loadingChats.delete(chatId);
        }
    }

    $effect(() => {
        const chatId = page.params.id;

        appStore.activeChatId = chatId;

        if (chatId) {
            void loadMessages(chatId);
        }
    });
</script>

<ChatView />