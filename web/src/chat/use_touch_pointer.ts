import { useSyncExternalStore } from 'react';

export const TOUCH_QUERY = '(pointer: coarse)';

function subscribe(listener: () => void): () => void {
  if (typeof window.matchMedia !== 'function') {
    return () => undefined;
  }
  const query = window.matchMedia(TOUCH_QUERY);
  query.addEventListener('change', listener);
  return () => query.removeEventListener('change', listener);
}

function read(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia(TOUCH_QUERY).matches;
}

export function useTouchPointer(): boolean {
  return useSyncExternalStore(subscribe, read, () => false);
}
