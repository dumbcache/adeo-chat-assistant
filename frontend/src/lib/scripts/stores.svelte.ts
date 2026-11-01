import type { Chat, Message } from '#lib/types.ts';

class AppStore {
	activeChatId = $state<string | undefined>(undefined);
	chats = $state<Chat[]>();
	messages = $state<Map<string, Message[]>>(new Map());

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

appStore.chats = [
	{ id: 'chat-1', title: 'Leave balance inquiry' },
	{ id: 'chat-2', title: 'Employee information' },
	{ id: 'chat-3', title: 'Expense reimbursement' }
];

appStore.messages = new Map<string, Message[]>([
	[
		'chat-1',
		[
			{
				id: 'msg-1',
				role: 'user',
				content:
					' Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed vestibulum, ex non eleifend tempus, ipsum diam placerat turpis, vitae scelerisque metus velit sit amet neque. Nulla eleifend ipsum ut tortor tincidunt, vitae lacinia diam pellentesque. Suspendisse luctus euismod nisl vitae auctor. Ut non ex id sem consequat fermentum sit amet id diam. Mauris fermentum, felis nec eleifend tincidunt, dui dui sodales diam, ac convallis massa ligula vel nunc. Cras placerat libero ac cursus accumsan. Nam varius purus nunc, sit amet mollis velit auctor eu. Etiam magna mi, laoreet id faucibus eu, ullamcorper a ex. Ut id turpis at magna faucibus tincidunt. Quisque lacinia massa luctus gravida tempor. Sed eget est ipsum. '
			},
			{
				id: 'msg-2',
				role: 'assistant',
				content:
					' Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed vestibulum, ex non eleifend tempus, ipsum diam placerat turpis, vitae scelerisque metus velit sit amet neque. Nulla eleifend ipsum ut tortor tincidunt, vitae lacinia diam pellentesque. Suspendisse luctus euismod nisl vitae auctor. Ut non ex id sem consequat fermentum sit amet id diam. Mauris fermentum, felis nec eleifend tincidunt, dui dui sodales diam, ac convallis massa ligula vel nunc. Cras placerat libero ac cursus accumsan. Nam varius purus nunc, sit amet mollis velit auctor eu. Etiam magna mi, laoreet id faucibus eu, ullamcorper a ex. Ut id turpis at magna faucibus tincidunt. Quisque lacinia massa luctus gravida tempor. Sed eget est ipsum. '
			},
			{
				id: 'msg-3',
				role: 'user',
				content:
					' Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed vestibulum, ex non eleifend tempus, ipsum diam placerat turpis, vitae scelerisque metus velit sit amet neque. Nulla eleifend ipsum ut tortor tincidunt, vitae lacinia diam pellentesque. Suspendisse luctus euismod nisl vitae auctor. Ut non ex id sem consequat fermentum sit amet id diam. Mauris fermentum, felis nec eleifend tincidunt, dui dui sodales diam, ac convallis massa ligula vel nunc. Cras placerat libero ac cursus accumsan. Nam varius purus nunc, sit amet mollis velit auctor eu. Etiam magna mi, laoreet id faucibus eu, ullamcorper a ex. Ut id turpis at magna faucibus tincidunt. Quisque lacinia massa luctus gravida tempor. Sed eget est ipsum. '
			},
			{
				id: 'msg-4',
				role: 'assistant',
				content:
					' Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed vestibulum, ex non eleifend tempus, ipsum diam placerat turpis, vitae scelerisque metus velit sit amet neque. Nulla eleifend ipsum ut tortor tincidunt, vitae lacinia diam pellentesque. Suspendisse luctus euismod nisl vitae auctor. Ut non ex id sem consequat fermentum sit amet id diam. Mauris fermentum, felis nec eleifend tincidunt, dui dui sodales diam, ac convallis massa ligula vel nunc. Cras placerat libero ac cursus accumsan. Nam varius purus nunc, sit amet mollis velit auctor eu. Etiam magna mi, laoreet id faucibus eu, ullamcorper a ex. Ut id turpis at magna faucibus tincidunt. Quisque lacinia massa luctus gravida tempor. Sed eget est ipsum. '
			}
		]
	],
	[
		'chat-2',
		[
			{ id: 'msg-3', role: 'user', content: 'Who is my reporting manager?' },
			{ id: 'msg-4', role: 'assistant', content: 'Your reporting manager is John Smith.' }
		]
	],
	[
		'chat-3',
		[
			{ id: 'msg-5', role: 'user', content: 'What is the status of my expense reimbursement?' },
			{ id: 'msg-6', role: 'assistant', content: 'Your reimbursement request is pending approval.' }
		]
	]
]);

appStore.activeChatId = 'chat-1';
