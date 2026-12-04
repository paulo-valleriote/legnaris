import { apiPath } from './fake_transport';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse, Transport } from '../api/transport';

export const BILLING_BASE_URL = 'http://api.test';

export const CHECKOUT_URL = 'https://checkout.stripe.com/c/pay/cs_test_abc';
export const PORTAL_URL = 'https://billing.stripe.com/p/session/bps_test_xyz';

export const FREE_NEVER_SUBSCRIBED = {
  plan: 'free',
  sheets: { character: { used: 0, limit: 1 } },
  llm_consent_at: null,
  llm_consent_version: null,
  subscription_status: null,
  payment_issue: false,
  refund_eligible: false,
  refund_state: null,
};

export const PAID_ACTIVE = {
  ...FREE_NEVER_SUBSCRIBED,
  plan: 'paid',
  subscription_status: 'active',
  current_period_end: '2026-12-16T00:00:00Z',
  cancel_at_period_end: false,
};

export type Route = HttpResponse | Promise<HttpResponse>;
export type RouteSequence = Route | readonly Route[];

export interface BillingScript {
  readonly plans: readonly Route[];
  readonly checkout?: RouteSequence;
  readonly portal?: RouteSequence;
  readonly refund?: RouteSequence;
  readonly stepUp?: RouteSequence;
  readonly stepUpVerify?: RouteSequence;
}

export function json(data: unknown, status = 200): HttpResponse {
  return { status, body: JSON.stringify({ data }) };
}

export function problem(code: string, message: string, status: number): HttpResponse {
  return { status, body: JSON.stringify({ error: { code, message } }) };
}

export const ACCEPTED: HttpResponse = { status: 202, body: '' };

const ROUTE_KEYS: Readonly<Record<string, keyof Omit<BillingScript, 'plans'>>> = {
  'POST /billing/checkout': 'checkout',
  'POST /billing/portal': 'portal',
  'POST /billing/refund': 'refund',
  'POST /auth/step-up': 'stepUp',
  'POST /auth/step-up/verify': 'stepUpVerify',
};

function pick(sequence: RouteSequence, read: number): Route {
  return Array.isArray(sequence)
    ? (sequence[Math.min(read, sequence.length - 1)] as Route)
    : (sequence as Route);
}

export function scriptedBilling(script: BillingScript) {
  const requests: HttpRequest[] = [];
  const reads = new Map<string, number>();
  let planReads = 0;

  const transport: Transport = (request) => {
    requests.push(request);
    const path = apiPath(request.url);

    if (request.method === 'GET' && path === '/me/plan') {
      const outcome = script.plans[Math.min(planReads, script.plans.length - 1)];
      planReads += 1;
      return Promise.resolve(outcome as Route);
    }

    const routeKey = `${request.method} ${path}`;
    const key = ROUTE_KEYS[routeKey];
    const route = key === undefined ? undefined : script[key];
    if (route === undefined) {
      return Promise.reject(new Error(`unexpected request ${request.method} ${path}`));
    }
    const read = reads.get(routeKey) ?? 0;
    reads.set(routeKey, read + 1);
    return Promise.resolve(pick(route, read));
  };

  return {
    transport,
    client: createApiClient({ baseUrl: BILLING_BASE_URL, transport, retryDelayMs: 0 }),
    requests,
    posts: (path: string) =>
      requests.filter((request) => request.method === 'POST' && request.url.endsWith(path)),
    planReads: () => planReads,
  };
}
