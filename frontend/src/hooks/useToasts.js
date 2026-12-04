import { useCallback, useState } from 'react';
import { EVENTS } from '../core/events/eventTypes';
import { useEventSubscription } from './useEventSubscription';

export function useToasts() {
  const [toasts, setToasts] = useState([]);

  const dismiss = useCallback((id) => {
    setToasts((prev) => prev.filter((item) => item.id !== id));
  }, []);

  useEventSubscription(EVENTS.TOAST_EMITTED, (payload) => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
    setToasts((prev) => [...prev, { id, kind: payload.kind || 'info', text: payload.text }]);
    setTimeout(() => dismiss(id), 4000);
  });

  return { toasts, dismiss };
}
