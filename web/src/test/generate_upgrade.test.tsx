import { apiPath } from './fake_transport';
import { describe, expect, it } from 'vitest';
import { fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient } from '@tanstack/react-query';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse, Transport } from '../api/transport';
import { renderApp } from './render';
import { TEMPLATE_ID, templateDetailPayload } from './sheet_fixtures';

const BASE_URL = 'http://api.test';
const VALID_CONCEPT = 'A wandering ranger of the north';
const UPGRADE_TITLE = 'AI generation is part of Pro';

const FREE_PLAN = {
  plan: 'free',
  sheets: {
    character: { used: 0, limit: 1 },
    npc: { used: 0, limit: 2 },
    enemy: { used: 0, limit: 2 },
  },
  owned_campaigns: { used: 0, limit: 1 },
};

const PAID_PLAN = {
  plan: 'paid',
  sheets: {
    character: { used: 0, limit: 10 },
    npc: { used: 0, limit: 50 },
    enemy: { used: 0, limit: 50 },
  },
  owned_campaigns: { used: 0, limit: 5 },
};

type Responder = HttpResponse | 'pending' | ((request: HttpRequest) => HttpResponse);

function ok(data: unknown, status = 200): HttpResponse {
  return { status, body: JSON.stringify({ data }) };
}

function fail(code: string, status: number): HttpResponse {
  return { status, body: JSON.stringify({ error: { code, message: code } }) };
}

function fakeTransport(routes: Record<string, Responder>) {
  const requests: HttpRequest[] = [];
  const transport: Transport = (request) => {
    requests.push(request);
    const key = `${request.method} ${apiPath(request.url)}`;
    const responder = routes[key];
    if (responder === undefined) {
      return Promise.reject(new Error(`unscripted ${key}`));
    }
    if (responder === 'pending') {
      return new Promise<HttpResponse>(() => undefined);
    }
    return Promise.resolve(typeof responder === 'function' ? responder(request) : responder);
  };
  return { requests, transport };
}

function countOf(requests: readonly HttpRequest[], method: string, path: string): number {
  return requests.filter((request) => request.method === method && apiPath(request.url) === path)
    .length;
}

function renderGenerateWith(routes: Record<string, Responder>) {
  const fake = fakeTransport({
    [`GET /templates/${TEMPLATE_ID}`]: ok(templateDetailPayload()),
    ...routes,
  });
  const client = createApiClient({ baseUrl: BASE_URL, transport: fake.transport });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  renderApp(`/generate/${TEMPLATE_ID}`, { client, queryClient });
  return fake;
}

describe('the upgrade fallback from the generation API (LGN-343)', () => {
  it('Error: PLAN_UPGRADE_REQUIRED opens the upgrade dialog and no inline alert', async () => {
    const user = userEvent.setup();
    renderGenerateWith({
      'GET /me/plan': ok(PAID_PLAN),
      'POST /generations': fail('PLAN_UPGRADE_REQUIRED', 403),
    });
    await screen.findByLabelText('Describe your character');
    fireEvent.change(screen.getByLabelText('Describe your character'), {
      target: { value: VALID_CONCEPT },
    });

    await user.click(screen.getByRole('button', { name: 'Generate' }));

    expect(await screen.findByRole('dialog', { name: UPGRADE_TITLE })).toBeInTheDocument();
    expect(screen.queryByRole('alert')).toBeNull();
  });
});

describe('the generation gate on Free (LGN-343)', () => {
  it('Edge: Free never sees the consent prompt and sends no request', async () => {
    const fake = renderGenerateWith({
      'GET /me/plan': ok({
        ...FREE_PLAN,
        llm_consent_required: true,
      }),
    });
    const user = userEvent.setup();
    await screen.findByLabelText('Describe your character');
    fireEvent.change(screen.getByLabelText('Describe your character'), {
      target: { value: VALID_CONCEPT },
    });

    await user.click(screen.getByRole('button', { name: 'Generate' }));

    expect(await screen.findByRole('dialog', { name: UPGRADE_TITLE })).toBeInTheDocument();
    expect(screen.queryByRole('dialog', { name: 'Send your concept to an AI model?' })).toBeNull();
    expect(countOf(fake.requests, 'POST', '/generations')).toBe(0);
    expect(countOf(fake.requests, 'PUT', '/me/llm-consent')).toBe(0);
  });
});
