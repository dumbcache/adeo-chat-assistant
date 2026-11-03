import type { Message } from '#lib/types.ts';

export type ChatEvent = {
	chatId?: string;
	status?: string;
	error?: string;
	message?: Message;
};

export type ChatCallbacks = {
	onCreate: (event: ChatEvent) => void;
	onStart: (event: ChatEvent) => void;
	onStatus: (event: ChatEvent) => void;
	onError: (event: ChatEvent) => void;
	onResponse: (event: ChatEvent) => void;
	onComplete: () => void;
};

export async function handleChat(
	signal: AbortSignal,
	chatId: string | undefined,
	message: string,
	callbacks: ChatCallbacks
) {
	const response = await fetch('/api/chat', {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json',
			Accept: 'text/event-stream'
		},
		body: JSON.stringify({
			chatId,
			message
		}),
		signal
	});

	if (!response.ok) {
		const errorText = await response.text();
		throw new Error(`HTTP ${response.status}: ${errorText}`);
	}

	if (!response.body) {
		throw new Error('Response has no readable stream');
	}

	const reader = response.body.getReader();
	const decoder = new TextDecoder();

	let buffer = '';
	let completed = false;

	function processEvent(block: string) {
		let eventName = 'message';
		let rawData = '';

		for (const line of block.split(/\r\n|\n|\r/)) {
			// Ignore comments and keep-alive lines.
			if (line.startsWith(':')) continue;

			const colonIndex = line.indexOf(':');

			const field = colonIndex === -1 ? line : line.slice(0, colonIndex);

			let value = colonIndex === -1 ? '' : line.slice(colonIndex + 1);

			// SSE removes one optional leading space.
			if (value.startsWith(' ')) {
				value = value.slice(1);
			}

			if (field === 'event') {
				eventName = value;
			} else if (field === 'data') {
				rawData = value;
			}
		}

		if (!rawData) return;

		const eventData: ChatEvent = JSON.parse(rawData);

		switch (eventName) {
			case 'create':
				callbacks.onCreate(eventData);
				break;

			case 'start':
				callbacks.onStart(eventData);
				break;

			case 'status':
				callbacks.onStatus(eventData);
				break;

			case 'response':
				callbacks.onResponse(eventData);
				break;

			case 'error':
				callbacks.onError(eventData);
				break;

			case 'complete':
				completed = true;
				callbacks.onComplete();
				break;
		}
	}

	try {
		while (true) {
			const { done, value } = await reader.read();

			if (done) break;

			buffer += decoder.decode(value, { stream: true });

			// Extract every complete SSE event.
			const events = buffer.split(/\r\n\r\n|\n\n|\r\r/);

			// Retain the final, potentially incomplete event.
			buffer = events.pop() ?? '';

			for (const event of events) {
				if (event.trim()) {
					processEvent(event);
				}
			}
		}

		// Flush remaining bytes from the decoder.
		buffer += decoder.decode();

		// Process a final event if the stream ended without a trailing delimiter.
		if (buffer.trim()) {
			processEvent(buffer);
		}

		if (!completed) {
			throw new Error('Stream ended without a complete event');
		}
	} finally {
		reader.releaseLock();
	}
}
