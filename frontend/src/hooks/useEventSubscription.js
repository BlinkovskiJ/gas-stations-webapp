import { useEffect, useRef } from 'react';
import { useDependencies } from '../core/di/AppProvider';

/**
 * Reusable hook subscribing a React component safely to an EventBus channel.
 */
export function useEventSubscription(eventName, handler) {
  const { eventBus } = useDependencies();
  const handlerRef = useRef(handler);
  handlerRef.current = handler;

  useEffect(() => {
    const unsubscribe = eventBus.subscribe(eventName, (payload) => {
      handlerRef.current(payload);
    });
    return unsubscribe;
  }, [eventBus, eventName]);
}
