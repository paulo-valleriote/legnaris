import type { HttpRequest, Transport } from './transport';

export interface SessionDelegate {
  currentAccessToken(): string | null;
  refresh(): Promise<string | null>;
  onUnauthorized(): Promise<void>;
  sessionVersion(): number;
}

export interface AuthenticatedTransportInput {
  readonly inner: Transport;
  readonly session: SessionDelegate;
}

import { API_VERSION_PREFIX } from './version';

const HEALTH_PATH = '/health';
const AUTH_PREFIX = `${API_VERSION_PREFIX}/auth/`;
const STEP_UP_PREFIX = `${API_VERSION_PREFIX}/auth/step-up`;
const ACCOUNT_PATH = `${API_VERSION_PREFIX}/auth/me`;

function isPublicPath(url: string): boolean {
  let pathname: string;

  try {
    pathname = new URL(url).pathname;
  } catch {
    pathname = url;
  }

  if (pathname === HEALTH_PATH) {
    return true;
  }

  if (pathname === ACCOUNT_PATH) {
    return false;
  }

  return pathname.startsWith(AUTH_PREFIX) && !pathname.startsWith(STEP_UP_PREFIX);
}

function withBearer(request: HttpRequest, token: string): HttpRequest {
  return { ...request, headers: { ...request.headers, Authorization: `Bearer ${token}` } };
}

export class SessionChangedError extends Error {
  constructor() {
    super('the session changed before the response arrived');
    this.name = 'SessionChangedError';
  }
}

export function createAuthenticatedTransport({
  inner,
  session,
}: AuthenticatedTransportInput): Transport {
  return async (request) => {
    if (isPublicPath(request.url)) {
      return inner(request);
    }

    const token = session.currentAccessToken();
    const version = session.sessionVersion();
    const response = await inner(token === null ? request : withBearer(request, token));

    if (session.sessionVersion() !== version) {
      throw new SessionChangedError();
    }

    if (token === null || response.status !== 401) {
      return response;
    }

    const refreshed = await session.refresh();

    if (session.sessionVersion() !== version) {
      return response;
    }

    if (refreshed === null) {
      await session.onUnauthorized();
      return response;
    }

    return inner(withBearer(request, refreshed));
  };
}
