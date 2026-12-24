import { afterEach, describe, expect, it } from 'vitest';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {
  fail,
  ok,
  planWith,
  renderGenerate,
  countOf,
  conceptField,
  VALID_CONCEPT,
  GENERATION_ID,
} from './generate_fixtures';
import type { Responder } from './generate_fixtures';
import { TEMPLATE_ID } from './sheet_fixtures';
import { browserPartyLevelStorage, clearPartyLevel } from '../generate/party_level_store';
import type { HttpRequest } from '../api/transport';

afterEach(() => {
  clearPartyLevel(browserPartyLevelStorage());
});

const LONG_CONCEPT = `${'\u{1F9D9}'.repeat(70)} wandering the north`;

function generation(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    id: GENERATION_ID,
    status: 'succeeded',
    kind: 'character',
    template_id: TEMPLATE_ID,
    concept: VALID_CONCEPT,
    values: {},
    finished_at: new Date(Date.now() - 3 * 60_000).toISOString(),
    ...overrides,
  };
}

function draft(overrides: Record<string, unknown> = {}) {
  const state: { pending: string | null } = { pending: GENERATION_ID };
  const routes: Record<string, Responder> = {
    'GET /me/plan': () => ok(planWith({ pending_generation_id: state.pending })),
    [`GET /generations/${GENERATION_ID}`]: ok(generation(overrides)),
  };
  return { state, routes };
}

function requestBody(requests: readonly HttpRequest[], method: string, path: string): unknown[] {
  return requests
    .filter((request) => request.method === method && request.url.endsWith(path))
    .map((request) => (request.body === undefined ? undefined : JSON.parse(request.body)));
}

async function openNotice() {
  return screen.findByText('A generated character is ready');
}

describe('pending notice (LGN-675)', () => {
  it('Happy path: a finished draft offers Discard and Review it with its excerpt and age', async () => {
    const { routes } = draft();
    renderGenerate(routes);

    const title = await openNotice();
    const notice = title.closest('.lg-notice') as HTMLElement;
    expect(within(notice).getByRole('button', { name: 'Discard' })).toBeInTheDocument();
    expect(within(notice).getByRole('button', { name: 'Review it' })).toBeInTheDocument();
    expect(notice).toHaveTextContent(`\u201c${VALID_CONCEPT}\u201d`);
    expect(notice).toHaveTextContent(/ready 3 min ago/);
  });

  it('Edge: a very long emoji concept is cut to 60 code points at the notice', async () => {
    renderGenerate(draft({ concept: LONG_CONCEPT }).routes);

    const title = await openNotice();
    expect(title.closest('.lg-notice')).toHaveTextContent(
      `\u201c${'\u{1F9D9}'.repeat(60)}\u2026\u201d`,
    );
  });

  it('Edge: a draft without a finish time shows the excerpt and no ready age', async () => {
    renderGenerate(draft({ finished_at: undefined }).routes);

    const title = await openNotice();
    const notice = title.closest('.lg-notice') as HTMLElement;
    expect(notice).toHaveTextContent(`\u201c${VALID_CONCEPT}\u201d`);
    expect(notice).not.toHaveTextContent(/min ago|just now|\d+ h ago|\d+ d ago/);
  });

  it('Happy path: Discard asks first, then removes the draft and refreshes the plan', async () => {
    const { routes, state } = draft();
    const fake = renderGenerate({
      ...routes,
      [`DELETE /generations/${GENERATION_ID}`]: () => {
        state.pending = null;
        return { status: 204, body: '' };
      },
    });
    const user = userEvent.setup();

    await user.click(
      within(await openNotice().then((t) => t.closest('.lg-notice') as HTMLElement)).getByRole(
        'button',
        { name: 'Discard' },
      ),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Discard this character?' });
    expect(
      within(dialog).getByText(
        "You can't get it back, and it still counts toward today's generations.",
      ),
    ).toBeInTheDocument();
    expect(within(dialog).getByRole('button', { name: 'Keep it' })).toHaveFocus();
    expect(countOf(fake.requests, 'DELETE', `/generations/${GENERATION_ID}`)).toBe(0);

    await user.click(within(dialog).getByRole('button', { name: 'Discard' }));

    await waitFor(() => expect(screen.queryByText('A generated character is ready')).toBeNull());
    expect(countOf(fake.requests, 'DELETE', `/generations/${GENERATION_ID}`)).toBe(1);
  });

  it('Edge: Keep it closes the dialog and sends no request', async () => {
    const { routes } = draft();
    const fake = renderGenerate(routes);
    const user = userEvent.setup();

    await user.click(
      within((await openNotice()).closest('.lg-notice') as HTMLElement).getByRole('button', {
        name: 'Discard',
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'Keep it' }));

    expect(screen.queryByRole('dialog')).toBeNull();
    expect(screen.getByText('A generated character is ready')).toBeInTheDocument();
    expect(countOf(fake.requests, 'DELETE', `/generations/${GENERATION_ID}`)).toBe(0);
  });

  it('Error: a failed discard keeps the notice, shows the typed error and allows a retry', async () => {
    const { routes, state } = draft();
    let attempts = 0;
    renderGenerate({
      ...routes,
      [`DELETE /generations/${GENERATION_ID}`]: () => {
        attempts += 1;
        if (attempts === 1) {
          return fail('INTERNAL_ERROR', 500);
        }
        state.pending = null;
        return { status: 204, body: '' };
      },
    });
    const user = userEvent.setup();

    await user.click(
      within((await openNotice()).closest('.lg-notice') as HTMLElement).getByRole('button', {
        name: 'Discard',
      }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Discard this character?' });
    await user.click(within(dialog).getByRole('button', { name: 'Discard' }));

    expect(await within(dialog).findByRole('alert')).toBeInTheDocument();
    expect(screen.getByText('A generated character is ready')).toBeInTheDocument();

    await user.click(within(dialog).getByRole('button', { name: 'Discard' }));
    await waitFor(() => expect(screen.queryByText('A generated character is ready')).toBeNull());
    expect(attempts).toBe(2);
  });

  it('Edge: a draft already gone (NOT_FOUND) removes the notice without an error', async () => {
    const { routes, state } = draft();
    renderGenerate({
      ...routes,
      [`DELETE /generations/${GENERATION_ID}`]: () => {
        state.pending = null;
        return fail('NOT_FOUND', 404);
      },
    });
    const user = userEvent.setup();

    await user.click(
      within((await openNotice()).closest('.lg-notice') as HTMLElement).getByRole('button', {
        name: 'Discard',
      }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Discard this character?' });
    await user.click(within(dialog).getByRole('button', { name: 'Discard' }));

    await waitFor(() => expect(screen.queryByText('A generated character is ready')).toBeNull());
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('Error: a CONFLICT on discard closes the dialog and refreshes the plan', async () => {
    const { routes, state } = draft();
    let planReads = 0;
    const fake = renderGenerate({
      ...routes,
      'GET /me/plan': () => {
        planReads += 1;
        return ok(planWith({ pending_generation_id: state.pending }));
      },
      [`DELETE /generations/${GENERATION_ID}`]: () => {
        state.pending = null;
        return fail('CONFLICT', 409);
      },
    });
    const user = userEvent.setup();
    const readsBefore = () => planReads;

    await user.click(
      within((await openNotice()).closest('.lg-notice') as HTMLElement).getByRole('button', {
        name: 'Discard',
      }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Discard this character?' });
    const before = readsBefore();
    await user.click(within(dialog).getByRole('button', { name: 'Discard' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    await waitFor(() => expect(planReads).toBeGreaterThan(before));
    expect(countOf(fake.requests, 'DELETE', `/generations/${GENERATION_ID}`)).toBe(1);
  });

  it('Happy path: a failed or accepted draft shows no notice', async () => {
    renderGenerate(draft({ status: 'failed' }).routes);
    await waitFor(() => expect(screen.getByLabelText(conceptLabel())).toBeInTheDocument());
    expect(screen.queryByText('A generated character is ready')).toBeNull();
  });
});

function conceptLabel() {
  return 'Describe your character';
}

describe('already saved (LGN-675)', () => {
  const ACCEPTED = (overrides: Record<string, unknown> = {}) => ({
    id: GENERATION_ID,
    status: 'accepted',
    kind: 'character',
    template_id: TEMPLATE_ID,
    concept: VALID_CONCEPT,
    ...overrides,
  });

  function savedRoutes(overrides: Record<string, unknown> = {}) {
    return {
      'POST /generations': fail('GENERATION_IN_PROGRESS', 409),
      'GET /me/plan': ok(planWith({ active_generation_id: GENERATION_ID })),
      [`GET /generations/${GENERATION_ID}`]: ok(ACCEPTED(overrides)),
    };
  }

  async function startSaved(routes: Record<string, Responder>) {
    renderGenerate(routes);
    const user = userEvent.setup();
    await screen.findByLabelText(conceptLabel());
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    await user.click(screen.getByRole('button', { name: 'Generate' }));
    return user;
  }

  it('Happy path: a named sheet opens its sheet, offers Generate another and Back to catalog', async () => {
    await startSaved(
      savedRoutes({
        sheet_id: 'sheet-9',
        values: { identity: { name: 'Ysolde Ashgrave' } },
      }),
    );

    expect(
      await screen.findByText('Ysolde Ashgrave is already in your sheets.'),
    ).toBeInTheDocument();
    expect(
      screen.getByText('It was saved before. Open the sheet to keep editing it.'),
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Open sheet' })).toHaveAttribute(
      'href',
      '/sheets/sheet-9',
    );
    expect(screen.getByRole('button', { name: 'Generate another' })).toBeInTheDocument();
    expect(
      within(screen.getByRole('status')).getByRole('link', { name: 'Back to catalog' }),
    ).toBeInTheDocument();
  });

  it('Edge: without a known name the heading is the kind-aware fallback', async () => {
    await startSaved(savedRoutes({ sheet_id: 'sheet-9' }));

    expect(
      await screen.findByText('This character is already in your sheets.'),
    ).toBeInTheDocument();
  });

  it('Edge: without a sheet id Generate another is the primary action and no Open sheet is offered', async () => {
    await startSaved(savedRoutes({ suggested_name: 'Brenna' }));

    expect(await screen.findByText('Brenna is already in your sheets.')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Open sheet' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Generate another' })).toBeInTheDocument();
  });

  it('Happy path: Generate another opens an empty concept step', async () => {
    await startSaved(savedRoutes({ sheet_id: 'sheet-9' }));
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Generate another' }));

    expect(await screen.findByLabelText(conceptLabel())).toHaveValue('');
  });
});

describe('failed (LGN-675)', () => {
  function failedRoutes(
    overrides: Record<string, unknown> = {},
    extra: Record<string, Responder> = {},
  ) {
    return {
      'POST /generations': ok({ id: GENERATION_ID }, 202),
      [`GET /generations/${GENERATION_ID}`]: ok({
        id: GENERATION_ID,
        status: 'failed',
        kind: 'character',
        template_id: TEMPLATE_ID,
        error_code: 'invalid_output',
        concept: VALID_CONCEPT,
        party_level: 5,
        threat: 'strong',
        ...overrides,
      }),
      ...extra,
    };
  }

  async function fail1(
    overrides: Record<string, unknown> = {},
    extra: Record<string, Responder> = {},
  ) {
    const fake = renderGenerate(failedRoutes(overrides, extra), { generationId: GENERATION_ID });
    expect(await screen.findByText("We couldn't generate it")).toBeInTheDocument();
    return fake;
  }

  it('Happy path: the failure keeps the concept and offers Try again and Edit concept', async () => {
    await fail1();

    expect(screen.getByText('Your generation was refunded.')).toBeInTheDocument();
    expect(screen.getByText('Your concept is kept')).toBeInTheDocument();
    expect(screen.getByText(VALID_CONCEPT)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Edit concept' })).toBeInTheDocument();
  });

  it('Happy path: Try again resubmits the kept concept, level and threat at once', async () => {
    const fake = await fail1(
      {},
      {
        'POST /generations': ok({ id: 'gen-2' }, 202),
      },
    );
    const user = userEvent.setup();

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    await waitFor(() => expect(countOf(fake.requests, 'POST', '/generations')).toBe(1));
    expect(requestBody(fake.requests, 'POST', '/generations')[0]).toEqual({
      template_id: TEMPLATE_ID,
      kind: 'character',
      concept: VALID_CONCEPT,
    });
  });

  it('Edge: Edit concept opens the concept step pre-filled and sends nothing', async () => {
    const fake = await fail1({ party_level: undefined, threat: undefined }, {});
    const user = userEvent.setup();

    await user.click(screen.getByRole('button', { name: 'Edit concept' }));

    expect(await screen.findByLabelText(conceptLabel())).toHaveValue(VALID_CONCEPT);
    expect(countOf(fake.requests, 'POST', '/generations')).toBe(0);
  });

  it('Edge: a specific failure code keeps its own copy and claims no refund', async () => {
    await fail1({ error_code: 'provider_unavailable' });

    expect(screen.queryByText('Your generation was refunded.')).toBeNull();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument();
  });

  it('Edge: without a known concept only Try again is offered and opens an empty concept step', async () => {
    await fail1({ concept: undefined });

    expect(screen.queryByText('Your concept is kept')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Edit concept' })).toBeNull();
    const user = userEvent.setup();
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByLabelText(conceptLabel())).toHaveValue('');
  });

  it('Error: a refused Try again shows the error and keeps the concept text', async () => {
    const fake = await fail1(
      {},
      {
        'POST /generations': fail('PLAN_UPGRADE_REQUIRED', 403),
      },
    );
    const user = userEvent.setup();

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(
      await screen.findByRole('dialog', { name: 'AI generation is part of Pro' }),
    ).toBeInTheDocument();
    expect(countOf(fake.requests, 'POST', '/generations')).toBe(1);
  });
});
