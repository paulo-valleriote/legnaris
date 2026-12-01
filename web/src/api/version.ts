export const API_VERSION_PREFIX = '/v1';

const UNVERSIONED_PATHS = [
  '/health',
  '/ready',
  '/metrics',
  '/csp-report',
  '/realtime/ws',
  '/billing/webhook',
];

function isUnversioned(path: string): boolean {
  const withoutQuery = path.split('?')[0] ?? path;
  return UNVERSIONED_PATHS.includes(withoutQuery);
}

export function versionedPath(path: string): string {
  if (isUnversioned(path)) {
    return path;
  }
  return `${API_VERSION_PREFIX}${path}`;
}
