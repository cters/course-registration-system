/**
 * Lightweight EventBus for semantic editor events
 * Maps low-level canvas events to high-level editor events
 */

export type EditorEventType =
  | "EDITOR_READY"
  | "SELECTION_CHANGE"
  | "TOOLBAR_BUTTON_CLICKED"
  | "MODEL_CHANGED"
  | "UNDO_REDO_CHANGED"
  | "NAVIGATION_GUARD_CONFIRM"
  | "DECISION_SERVICE_REFERENCE_UPDATED"
  | "CANVAS_DOUBLE_CLICK"
  | "CANVAS_RIGHT_CLICK"
  | "MODEL_SAVED";

export interface EditorEvent {
  type: EditorEventType;
  payload?: any;
  timestamp?: number;
}

type EventListener = (event: EditorEvent) => void;

class EventBusImpl {
  private listeners: Map<EditorEventType, Set<EventListener>> = new Map();
  private eventHistory: EditorEvent[] = [];
  private maxHistorySize = 100;

  /**
   * Subscribe to an event
   */
  on(eventType: EditorEventType, listener: EventListener): void {
    if (!this.listeners.has(eventType)) {
      this.listeners.set(eventType, new Set());
    }
    this.listeners.get(eventType)!.add(listener);
  }

  /**
   * Subscribe to an event (one-time only)
   */
  once(eventType: EditorEventType, listener: EventListener): void {
    const wrappedListener = (event: EditorEvent) => {
      listener(event);
      this.off(eventType, wrappedListener);
    };
    this.on(eventType, wrappedListener);
  }

  /**
   * Unsubscribe from an event
   */
  off(eventType: EditorEventType, listener: EventListener): void {
    if (!this.listeners.has(eventType)) return;
    this.listeners.get(eventType)!.delete(listener);
  }

  /**
   * Publish an event to all listeners
   */
  emit(eventType: EditorEventType, payload?: any): void {
    const event: EditorEvent = {
      type: eventType,
      payload,
      timestamp: Date.now(),
    };

    // Add to history
    this.eventHistory.push(event);
    if (this.eventHistory.length > this.maxHistorySize) {
      this.eventHistory.shift();
    }

    // Notify listeners
    const listeners = this.listeners.get(eventType);
    if (listeners) {
      listeners.forEach((listener) => {
        try {
          listener(event);
        } catch (error) {
          console.error(
            `Error in event listener for ${eventType}:`,
            error
          );
        }
      });
    }
  }

  /**
   * Get event history
   */
  getHistory(): EditorEvent[] {
    return [...this.eventHistory];
  }

  /**
   * Clear all listeners and history
   */
  clear(): void {
    this.listeners.clear();
    this.eventHistory = [];
  }

  /**
   * Get listener count for an event type
   */
  listenerCount(eventType: EditorEventType): number {
    return this.listeners.get(eventType)?.size ?? 0;
  }
}

// Singleton instance
export const eventBus = new EventBusImpl();
