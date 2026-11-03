export type Message = {
	id?: string;
	role?: string;
	createdAt?: string;
	text?: string;
	data?: Record<string, unknown>[];
};

export type Chat = {
	id?: string;
	title?: string;
	createAt?: string;
	updateAt?: string;
};
