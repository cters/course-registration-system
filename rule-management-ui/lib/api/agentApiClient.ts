/**
 * Agent API Client
 *
 * SSE-based client for the AI agent chat completion endpoint.
 * Streams events from POST /chat/completion/stream using EventSource-like
 * manual fetch + ReadableStream (POST is not supported by native EventSource).
 */
  
import type { CompletionRequest, SSEEvent } from '@/lib/types/chat.types';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8081/v1/api';

const buildUrl = (path: string) => {
  if (!API_BASE_URL) return path;
  return `${API_BASE_URL}${path}`;
};

/**
 * Parses a raw SSE text chunk into individual events.
 * SSE format:
 *   event: <type>\n
 *   data: <json>\n
 *   \n
 */
function parseSSEChunk(chunk: string): SSEEvent[] {
  const events: SSEEvent[] = [];
  const blocks = chunk.split('\n\n').filter(Boolean);

  for (const block of blocks) {
    const lines = block.split('\n');
    let eventType = '';
    let data = '';

    for (const line of lines) {
      if (line.startsWith('event: ')) {
        eventType = line.slice(7);
      } else if (line.startsWith('data: ')) {
        data = line.slice(6);
      }
      // Ignore comments (lines starting with ':')
    }

    if (eventType && data) {
      try {
        const parsed = JSON.parse(data) as SSEEvent;
        // Ensure the type from the event: line takes precedence
        parsed.type = eventType as SSEEvent['type'];
        events.push(parsed);
      } catch {
        // Skip malformed JSON
        console.warn('Failed to parse SSE data:', data);
      }
    }
  }

  return events;
}

export interface StreamCallbacks {
  onEvent: (event: SSEEvent) => void;
  onError: (error: Error) => void;
  onComplete: () => void;
}

/**
 * Sends a chat completion request and streams SSE events back.
 * Returns an AbortController so the caller can cancel the stream.
 *
 * Usage:
 *   const controller = streamCompletion(request, {
 *     onEvent: (e) => console.log(e),
 *     onError: (e) => console.error(e),
 *     onComplete: () => console.log('done'),
 *   });
 *   // To cancel: controller.abort();
 */
export function streamCompletion(
  request: CompletionRequest,
  callbacks: StreamCallbacks,
): AbortController {
  const controller = new AbortController();

  const url = buildUrl('/chat/completion/stream');

  (async () => {
    try {
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(request),
        signal: controller.signal,
      });

      if (!response.ok) {
        const text = await response.text();
        throw new Error(`Agent API error (${response.status}): ${text}`);
      }

      if (!response.body) {
        throw new Error('No response body for SSE stream');
      }

      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });

        // Process complete SSE blocks (delimited by double newline)
        const lastDoubleNewline = buffer.lastIndexOf('\n\n');
        if (lastDoubleNewline !== -1) {
          const complete = buffer.slice(0, lastDoubleNewline + 2);
          buffer = buffer.slice(lastDoubleNewline + 2);

          const events = parseSSEChunk(complete);
          for (const event of events) {
            callbacks.onEvent(event);
          }
        }
      }

      // Process any remaining buffer
      if (buffer.trim()) {
        const events = parseSSEChunk(buffer);
        for (const event of events) {
          callbacks.onEvent(event);
        }
      }

      callbacks.onComplete();
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        // Stream was cancelled by user — not an error
        callbacks.onComplete();
        return;
      }
      callbacks.onError(err instanceof Error ? err : new Error(String(err)));
    }
  })();

  return controller;
}

/**
 * Generates a unique conversation ID (UUID v4 format).
 * Backend expects a valid UUID for database persistence.
 */
export function generateConversationId(): string {
  // Generate UUID v4 (crypto.randomUUID() in modern browsers)
  if (typeof crypto !== 'undefined' && crypto.randomUUID) {
    return crypto.randomUUID();
  }
  
  // Fallback for environments without crypto.randomUUID
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    const v = c === 'x' ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}
