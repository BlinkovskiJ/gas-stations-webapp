/**
 * Isolated in-memory Publish/Subscribe event bus for decoupled module communication.
 */
export class EventBus {
  constructor() {
    this.listeners = new Map();
  }

  /**
   * Registers a callback for a given event name and returns an unsubscribe handle.
   */
  subscribe(eventName, handler) {
    if (typeof handler !== 'function') {
      throw new TypeError('Event handler must be a function');
    }
    if (!this.listeners.has(eventName)) {
      this.listeners.set(eventName, new Set());
    }
    const bucket = this.listeners.get(eventName);
    bucket.add(handler);

    return () => {
      bucket.delete(handler);
      if (bucket.size === 0) {
        this.listeners.delete(eventName);
      }
    };
  }

  /**
   * Dispatches an event synchronously to all active subscribers while isolating handler failures.
   */
  publish(eventName, payload) {
    const bucket = this.listeners.get(eventName);
    if (!bucket) return;
    for (const handler of Array.from(bucket)) {
      try {
        handler(payload);
      } catch (err) {
        // Isolate subscriber errors so one failing widget does not break others.
        console.error(`EventBus handler error [${eventName}]:`, err);
      }
    }
  }

  clear() {
    this.listeners.clear();
  }
}
