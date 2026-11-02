export type Message = {
	id: string;
	role: 'user' | 'assistant';
	content: Content;
};

export type Chat = {
	id: string;
	title: string;
};

export type Content = {
	text: string;
	data?: object;
};
