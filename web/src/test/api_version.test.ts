import { describe, expect, it } from 'vitest';
import { API_VERSION_PREFIX, versionedPath } from '../api/version';

describe('the API version prefix (LGN-555)', () => {
  it('Happy path: one prefix is added to every product path', () => {
    expect(API_VERSION_PREFIX).toBe('/v1');
    expect(versionedPath('/templates')).toBe('/v1/templates');
    expect(versionedPath('/auth/refresh')).toBe('/v1/auth/refresh');
    expect(versionedPath('/realtime/ticket')).toBe('/v1/realtime/ticket');
    expect(versionedPath('/funnel/home')).toBe('/v1/funnel/home');
  });

  it('Edge: a query string is carried after the path, never before the prefix', () => {
    expect(versionedPath('/sheets/owned?kind=character')).toBe('/v1/sheets/owned?kind=character');
  });

  it('Happy path: the operational and streaming routes stay unversioned', () => {
    for (const path of [
      '/health',
      '/ready',
      '/metrics',
      '/csp-report',
      '/realtime/ws',
      '/billing/webhook',
    ]) {
      expect(versionedPath(path)).toBe(path);
    }
  });

  it('Edge: an unversioned route keeps its query string untouched', () => {
    expect(versionedPath('/csp-report?x=1')).toBe('/csp-report?x=1');
  });
});
