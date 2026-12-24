/// <reference lib="webworker" />

import { clientsClaim } from 'workbox-core';
import { matchPrecache, precacheAndRoute } from 'workbox-precaching';
import { registerRoute, setCatchHandler } from 'workbox-routing';
import { StaleWhileRevalidate, NetworkOnly } from 'workbox-strategies';
import { ExpirationPlugin } from 'workbox-expiration';
import {
  isAuthPath,
  isRuntimeCacheable,
  LEGACY_RUNTIME_CACHE_NAMES,
  RUNTIME_CACHE_NAME,
  RUNTIME_CONFIG_PATH,
} from './cache_rules';

const SHELL_URL = '/index.html';

const MANIFEST = self.__WB_MANIFEST as Array<{ url: string; revision?: string | null }>;

precacheAndRoute(
  MANIFEST.filter((entry) => {
    const url = entry.url;
    return !url.includes('/auth/') && !url.includes('/csp-report');
  }),
);

clientsClaim();

self.addEventListener('activate', (event: ExtendableEvent) => {
  event.waitUntil(
    Promise.all(LEGACY_RUNTIME_CACHE_NAMES.map((name) => caches.delete(name))).then(() => undefined),
  );
});

registerRoute(
  ({ request, url }) =>
    isRuntimeCacheable(
      {
        url: url.href,
        method: request.method,
        hasAuthorization: request.headers.has('Authorization'),
        isNavigation: request.mode === 'navigate',
      },
      self.location.origin,
    ),
  new StaleWhileRevalidate({
    cacheName: RUNTIME_CACHE_NAME,
    plugins: [new ExpirationPlugin({ maxEntries: 50, maxAgeSeconds: 86400 })],
  }),
);

registerRoute(
  ({ request, url }) =>
    request.mode === 'navigate' &&
    url.origin === self.location.origin &&
    url.pathname !== RUNTIME_CONFIG_PATH &&
    !isAuthPath(url.href),
  new NetworkOnly(),
);

setCatchHandler(async ({ request }) => {
  if (request.mode === 'navigate') {
    return (await matchPrecache(SHELL_URL)) ?? Response.error();
  }
  return Response.error();
});
