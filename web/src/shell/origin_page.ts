import { useEffect } from 'react';
import { useLocation } from 'react-router-dom';
import { FEEDBACK_PATH } from '../app/routes';

const UUID = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi;

let origin = '';

export function routeOf(pathname: string): string {
  if (pathname.startsWith('/join/')) {
    return '/join/:code';
  }
  return pathname.replace(UUID, ':id');
}

export function originPage(): string {
  return origin;
}

export function forgetOriginPage(): void {
  origin = '';
}

export function useRememberOriginPage(): void {
  const { pathname } = useLocation();
  useEffect(() => {
    if (pathname !== FEEDBACK_PATH) {
      origin = routeOf(pathname);
    }
  }, [pathname]);
}
