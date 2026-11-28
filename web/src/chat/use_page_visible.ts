import { useSyncExternalStore } from 'react';

function subscribe(listener: () => void): () => void {
  if (typeof document === 'undefined') {
    return () => undefined;
  }
  document.addEventListener('visibilitychange', listener);
  return () => document.removeEventListener('visibilitychange', listener);
}

function read(): boolean {
  return typeof document === 'undefined' || document.visibilityState !== 'hidden';
}

export function usePageVisible(): boolean {
  return useSyncExternalStore(subscribe, read, () => true);
}
