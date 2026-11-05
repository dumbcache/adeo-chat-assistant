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

export interface CatalogAction {
	label: string;
	prompt: string;
}

export type ActionCatalog = Record<string, CatalogAction[]>;
