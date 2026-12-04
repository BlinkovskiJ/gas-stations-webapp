import { describe, it, expect, vi } from 'vitest';
import { EventBus } from '../EventBus';

describe('EventBus', () => {
  it('delivers published payload to subscribers and supports unsubscribe', () => {
    const bus = new EventBus();
    const received = [];

    const unsub = bus.subscribe('station:selected', (payload) => received.push(payload.id));
    bus.publish('station:selected', { id: 1 });
    unsub();
    bus.publish('station:selected', { id: 2 });

    expect(received).toEqual([1]);
  });

  it('isolates exceptions thrown by one subscriber', () => {
    const bus = new EventBus();
    const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
    const secondHandler = vi.fn();

    bus.subscribe('test:event', () => {
      throw new Error('boom');
    });
    bus.subscribe('test:event', secondHandler);

    bus.publish('test:event', { ok: true });

    expect(secondHandler).toHaveBeenCalledWith({ ok: true });
    consoleSpy.mockRestore();
  });
});
