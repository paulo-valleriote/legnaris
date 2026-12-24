import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { PREVIEW_THROTTLE_MS } from '../generate/generation_flow';
import {
  BASE_URL,
  GENERATION_ID,
  VALID_CONCEPT,
  conceptField,
  countOf,
  fail,
  generateButton,
  ok,
  planWith,
  renderGenerate,
  routed,
} from './generate_fixtures';
import { renderApp } from './render';
import { ROUTE } from './generate_fixtures';
import { TEMPLATE_ID, templateDetailPayload } from './sheet_fixtures';
import { createApiClient } from '../api/client';
import { QueryClient } from '@tanstack/react-query';

const PREVIEW_PATH = `/templates/${TEMPLATE_ID}/preview`;
const SUCCEEDED = {
  id: GENERATION_ID,
  status: 'succeeded',
  kind: 'character',
  template_id: TEMPLATE_ID,
  values: { identity: { characterName: 'Aragorn', level: 3 } },
  suggested_name: 'Aragorn',
  created_at: '2026-11-14T10:00:00Z',
};

function succeededRoutes(
  extra: Record<string, ReturnType<typeof ok> | ReturnType<typeof fail>> = {},
) {
  return {
    'POST /generations': ok({ id: GENERATION_ID }, 202),
    [`GET /generations/${GENERATION_ID}`]: ok(SUCCEEDED),
    ...extra,
  };
}

async function reachReview(
  routes: Record<string, ReturnType<typeof ok> | ReturnType<typeof fail>> = {},
  plan: Record<string, unknown> = {},
) {
  const user = userEvent.setup();
  const fake = renderGenerate({ ...succeededRoutes(routes), 'GET /me/plan': ok(planWith(plan)) });
  await screen.findByLabelText('Describe your character');
  fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
  await user.click(generateButton());
  await screen.findByRole('heading', { name: 'Review your character' });
  return { user, fake };
}

describe('review step name prefill (LGN-196, LGN-233)', () => {
  it('Happy path: a generated identity.name prefills the editable Sheet name', async () => {
    const { user, fake } = await reachReview({
      [`GET /generations/${GENERATION_ID}`]: ok({
        ...SUCCEEDED,
        values: { identity: { name: 'Brenna' } },
        suggested_name: 'Suggested',
      }),
      [`POST /generations/${GENERATION_ID}/accept`]: ok({ sheet_id: 'sheet-9' }, 201),
    });

    const name = screen.getByLabelText('Sheet name');
    expect(name).toHaveValue('Brenna');
    expect(name).not.toHaveAttribute('readonly');

    await user.click(screen.getByRole('button', { name: 'Save to my sheets' }));

    await waitFor(() =>
      expect(fake.requests.filter((request) => request.url.endsWith('/accept'))).toHaveLength(1),
    );
    const accepted = fake.requests.find((request) => request.url.endsWith('/accept'));
    expect(JSON.parse(accepted?.body ?? '{}').sheet_name).toBe('Brenna');
  });

  it('Happy path: the Sheet name is prefilled from the server suggested name', async () => {
    await reachReview();

    expect(screen.getByLabelText('Sheet name')).toHaveValue('Aragorn');
  });

  it('Edge: an absent suggested name leaves the Sheet name empty and Save stays clickable', async () => {
    const withoutSuggestion = { ...SUCCEEDED, suggested_name: undefined };
    await reachReview({
      [`GET /generations/${GENERATION_ID}`]: ok(JSON.parse(JSON.stringify(withoutSuggestion))),
    });

    expect(screen.getByLabelText('Sheet name')).toHaveValue('');
    expect(screen.getByRole('button', { name: 'Save to my sheets' })).toBeEnabled();
  });

  it('Edge: a null suggested name leaves the Sheet name empty, never a placeholder', async () => {
    await reachReview({
      [`GET /generations/${GENERATION_ID}`]: ok({ ...SUCCEEDED, suggested_name: null }),
    });

    expect(screen.getByLabelText('Sheet name')).toHaveValue('');
  });

  it('Edge: a blank suggested name leaves the Sheet name empty and required', async () => {
    await reachReview({
      [`GET /generations/${GENERATION_ID}`]: ok({ ...SUCCEEDED, suggested_name: '   ' }),
    });

    expect(screen.getByLabelText('Sheet name')).toHaveValue('');
    expect(screen.getByRole('button', { name: 'Save to my sheets' })).toBeEnabled();
  });

  it('Edge: a typed name is kept and not overwritten by the generated one', async () => {
    const { user } = await reachReview();
    const name = screen.getByLabelText('Sheet name');

    await user.clear(name);
    await user.type(name, 'Strider');

    expect(name).toHaveValue('Strider');
  });
});

describe('review step derived values (LGN-196, throttled preview)', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  async function flush() {
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
  }

  it('Happy path: an edit sends the changed delta to the template preview', async () => {
    const fake = renderGenerate(
      succeededRoutes({ [`POST ${PREVIEW_PATH}`]: ok({ identity: { level: 4 } }) }),
    );
    await flush();
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    fireEvent.click(generateButton());
    await flush();

    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });
    await flush();

    expect(countOf(fake.requests, 'POST', PREVIEW_PATH)).toBe(1);
    const sent = fake.requests.find((request) => request.url.endsWith(PREVIEW_PATH));
    expect(JSON.parse(sent?.body ?? '{}').data.identity.level).toBe(4);
  });

  it('Edge: two quick edits send one preview at once and the second only after the window', async () => {
    const fake = renderGenerate(succeededRoutes({ [`POST ${PREVIEW_PATH}`]: ok({}) }));
    await flush();
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    fireEvent.click(generateButton());
    await flush();
    const level = screen.getByRole('textbox', { name: 'Level' });

    fireEvent.change(level, { target: { value: '4' } });
    await flush();
    fireEvent.change(level, { target: { value: '5' } });
    await flush();
    expect(countOf(fake.requests, 'POST', PREVIEW_PATH)).toBe(1);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(PREVIEW_THROTTLE_MS);
    });
    expect(countOf(fake.requests, 'POST', PREVIEW_PATH)).toBe(2);
  });

  it('Edge: a failed preview keeps the edited value and says the figures could not update', async () => {
    renderGenerate(succeededRoutes({ [`POST ${PREVIEW_PATH}`]: fail('INTERNAL_ERROR', 500) }));
    await flush();
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    fireEvent.click(generateButton());
    await flush();

    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });
    await flush();

    expect(screen.getByRole('textbox', { name: 'Level' })).toHaveValue('4');
    expect(
      screen.getByText('The figures could not be recalculated. Your edits are kept.'),
    ).toBeInTheDocument();
  });
});

describe('regenerate (LGN-196, LGN-342)', () => {
  it('Happy path: regenerate goes back to the concept step', async () => {
    const { user } = await reachReview();

    await user.click(screen.getByRole('button', { name: 'Regenerate' }));

    expect(await screen.findByLabelText('Describe your character')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('Edge: regenerating with unsaved edits asks before discarding them', async () => {
    const { user } = await reachReview();
    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });

    await user.click(screen.getByRole('button', { name: 'Regenerate' }));

    const dialog = await screen.findByRole('dialog', { name: 'Discard your edits?' });
    expect(
      within(dialog).getByText('Your changes to this draft will be lost.'),
    ).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Review your character' })).toBeInTheDocument();
  });

  it('Happy path: confirming the discard returns to the concept step', async () => {
    const { user } = await reachReview();
    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });
    await user.click(screen.getByRole('button', { name: 'Regenerate' }));

    const dialog = await screen.findByRole('dialog', { name: 'Discard your edits?' });
    await user.click(within(dialog).getByRole('button', { name: 'Regenerate' }));

    expect(await screen.findByLabelText('Describe your character')).toBeInTheDocument();
  });
});

describe('resume from the catalog (LGN-196)', () => {
  it('Happy path: a notice handed over with the route resumes the waiting generation', async () => {
    renderGenerate(succeededRoutes(), { generationId: GENERATION_ID });

    expect(
      await screen.findByRole('heading', { name: 'Review your character' }),
    ).toBeInTheDocument();
  });

  it('Edge: the catalog notice opens the waiting generation through its template', async () => {
    const fake = routed({
      'GET /templates': ok([
        {
          id: TEMPLATE_ID,
          name: 'Fantasy',
          default: true,
          kinds: ['character', 'npc', 'enemy'],
          fields: {},
        },
      ]),
      [`GET /templates/${TEMPLATE_ID}`]: ok(templateDetailPayload()),
      'GET /me/plan': ok(planWith({ active_generation_id: GENERATION_ID })),
      [`GET /generations/${GENERATION_ID}`]: ok(SUCCEEDED),
    });
    const client = createApiClient({ baseUrl: BASE_URL, transport: fake.transport });
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const user = userEvent.setup();
    renderApp('/', { client, queryClient });

    await user.click(await screen.findByRole('button', { name: 'Review it' }));

    expect(
      await screen.findByRole('heading', { name: 'Review your character' }),
    ).toBeInTheDocument();
    expect(countOf(fake.requests, 'POST', '/generations')).toBe(0);
  });

  it('Happy path: the catalog notice names its kind and resumes an enemy generation (LGN-187)', async () => {
    const fake = routed({
      'GET /templates': ok([
        {
          id: TEMPLATE_ID,
          name: 'Fantasy',
          default: true,
          kinds: ['character', 'npc', 'enemy'],
          fields: {},
        },
      ]),
      [`GET /templates/${TEMPLATE_ID}`]: ok(templateDetailPayload()),
      'GET /me/plan': ok(planWith({ active_generation_id: GENERATION_ID })),
      [`GET /generations/${GENERATION_ID}`]: ok({ ...SUCCEEDED, kind: 'enemy' }),
    });
    const client = createApiClient({ baseUrl: BASE_URL, transport: fake.transport });
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const user = userEvent.setup();
    renderApp('/', { client, queryClient });

    const text = await screen.findByText('A generated enemy is ready');
    const notice = text.closest('.lg-notice');
    expect(notice).not.toBeNull();
    await user.click(within(notice as HTMLElement).getByRole('button', { name: 'Review it' }));

    expect(await screen.findByRole('heading', { name: 'Review your enemy' })).toBeInTheDocument();
    expect(countOf(fake.requests, 'POST', '/generations')).toBe(0);
  });
});

const reviewKinds = [
  {
    kind: 'character',
    title: 'Review your character',
    note: "Generated values are a starting point. Check them against your game system's rules and confirm the details with your game master.",
  },
  {
    kind: 'npc',
    title: 'Review your NPC',
    note: "Generated values are a starting point. Check them against your game system's rules and adjust the details to fit your session.",
  },
  {
    kind: 'enemy',
    title: 'Review your enemy',
    note: "Generated values are a starting point. Check them against your game system's rules and adjust the details to fit your encounter.",
  },
] as const;

async function reachReviewOfKind(kind: string, title: string) {
  const user = userEvent.setup();
  renderGenerate({
    ...succeededRoutes({ [`GET /generations/${GENERATION_ID}`]: ok({ ...SUCCEEDED, kind }) }),
    'GET /me/plan': ok(planWith()),
  });
  await screen.findByLabelText('Describe your character');
  fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
  await user.click(generateButton());
  await screen.findByRole('heading', { name: title });
}

describe('review step starting-point note', () => {
  it.each(reviewKinds)(
    'Happy path: the $kind review shows its own starting-point note',
    async ({ kind, title, note }) => {
      await reachReviewOfKind(kind, title);

      expect(screen.getByText(note)).toHaveClass('lg-generate__review-note');
    },
  );

  it('Edge: the review section is described by its note', async () => {
    await reachReviewOfKind('character', 'Review your character');

    const section = screen.getByRole('region', { name: 'Review your character' });
    expect(section).toHaveAttribute('aria-describedby', 'generate-review-note');
    const note = document.getElementById('generate-review-note');
    expect(note).not.toBeNull();
    expect(section).toContainElement(note);
    expect(note).toHaveTextContent(reviewKinds[0].note);
  });

  it('Edge: the note is absent while the generation is still running', async () => {
    renderGenerate({
      'POST /generations': ok({ id: GENERATION_ID }, 202),
      [`GET /generations/${GENERATION_ID}`]: ok({
        id: GENERATION_ID,
        status: 'running',
        kind: 'character',
        template_id: TEMPLATE_ID,
        created_at: '2026-11-14T10:00:00Z',
      }),
    });
    await screen.findByLabelText('Describe your character');
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    await userEvent.setup().click(generateButton());

    expect(await screen.findByText(/Generating your character/)).toBeInTheDocument();
    expect(document.querySelector('.lg-generate__review-note')).toBeNull();
    expect(screen.queryByText(reviewKinds[0].note)).toBeNull();
  });

  it('Edge: the note is absent when the generation fails', async () => {
    renderGenerate({
      'POST /generations': ok({ id: GENERATION_ID }, 202),
      [`GET /generations/${GENERATION_ID}`]: ok({
        id: GENERATION_ID,
        status: 'failed',
        kind: 'character',
        template_id: TEMPLATE_ID,
        error_code: 'invalid_output',
        created_at: '2026-11-14T10:00:00Z',
      }),
    });
    await screen.findByLabelText('Describe your character');
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    await userEvent.setup().click(generateButton());

    expect(await screen.findByText(/We couldn't generate it/)).toBeInTheDocument();
    expect(document.querySelector('.lg-generate__review-note')).toBeNull();
    expect(screen.queryByText(reviewKinds[0].note)).toBeNull();
  });
});

describe('review sheet save and name rules (LGN-673)', () => {
  it('Edge: a blank Sheet name keeps Save clickable, makes no request and asks for a name', async () => {
    const fake = await reachReviewWithFake({
      [`GET /generations/${GENERATION_ID}`]: ok({ ...SUCCEEDED, suggested_name: null }),
    });

    fireEvent.click(screen.getByRole('button', { name: 'Save to my sheets' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('Give your sheet a name.');
    expect(countOf(fake.requests, 'POST', `/generations/${GENERATION_ID}/accept`)).toBe(0);
    expect(screen.getByLabelText('Sheet name')).toHaveFocus();
  });

  it('Error: a failed save keeps the draft, shows the error and re-enables Save', async () => {
    const { user, fake } = await reachReview({
      [`POST /generations/${GENERATION_ID}/accept`]: fail('INTERNAL_ERROR', 500),
    });
    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });

    await user.click(screen.getByRole('button', { name: 'Save to my sheets' }));

    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Level' })).toHaveValue('4');
    expect(screen.getByRole('button', { name: 'Save to my sheets' })).toBeEnabled();
    expect(countOf(fake.requests, 'POST', `/generations/${GENERATION_ID}/accept`)).toBe(1);
  });

  it('Edge: review edits are never written to browser storage', async () => {
    const setItem = vi.spyOn(Storage.prototype, 'setItem');
    try {
      await reachReview({ [`POST ${PREVIEW_PATH}`]: ok({}) });
      const writesBefore = setItem.mock.calls.length;

      fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });

      expect(setItem.mock.calls.length).toBe(writesBefore);
    } finally {
      setItem.mockRestore();
    }
  });

  it('Happy path: switching tabs keeps an edit made in another tab', async () => {
    const { user } = await reachReview();
    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });

    await user.click(screen.getByRole('tab', { name: 'Ability' }));
    await user.click(screen.getByRole('tab', { name: 'Identity' }));

    expect(screen.getByRole('textbox', { name: 'Level' })).toHaveValue('4');
  });
});

async function reachReviewWithFake(routes: Record<string, ReturnType<typeof ok>>) {
  const user = userEvent.setup();
  const fake = renderGenerate({ ...succeededRoutes(routes), 'GET /me/plan': ok(planWith()) });
  await screen.findByLabelText('Describe your character');
  fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
  await user.click(generateButton());
  await screen.findByRole('heading', { name: 'Review your character' });
  return fake;
}

describe('review sheet edit and discard rules (LGN-673)', () => {
  it('Happy path: the discard dialog focuses Keep editing', async () => {
    const { user } = await reachReview();
    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });
    await user.click(screen.getByRole('button', { name: 'Regenerate' }));

    const dialog = await screen.findByRole('dialog', { name: 'Discard your edits?' });

    expect(within(dialog).getByRole('button', { name: 'Keep editing' })).toHaveFocus();
  });

  it('Edge: an edit clears the error of a failed save', async () => {
    const { user } = await reachReview({
      [`POST /generations/${GENERATION_ID}/accept`]: fail('INTERNAL_ERROR', 500),
    });
    await user.click(screen.getByRole('button', { name: 'Save to my sheets' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();

    fireEvent.change(screen.getByRole('textbox', { name: 'Level' }), { target: { value: '4' } });

    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
  });

  it('Edge: a failed template load shows the error with a retry, not an empty review', async () => {
    const fake = routed({
      [`GET /templates/${TEMPLATE_ID}`]: fail('INTERNAL_ERROR', 500),
      'GET /me/plan': ok(planWith()),
      'POST /generations': ok({ id: GENERATION_ID }, 202),
      [`GET /generations/${GENERATION_ID}`]: ok(SUCCEEDED),
    });
    const client = createApiClient({ baseUrl: BASE_URL, transport: fake.transport });
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    renderApp(ROUTE, {
      client,
      queryClient,
      routeState: { generationId: GENERATION_ID },
    });

    expect(await screen.findByRole('button', { name: 'Try again' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Save to my sheets' })).toBeNull();
  });
});

describe('review sheet generic name field (LGN-673)', () => {
  const NAMED_FIELDS = {
    identity: {
      label: 'Identity',
      children: {
        name: { schema: { type: 'text', label: 'Name', is_editable: true, default: 0 } },
        level: { schema: { type: 'number', label: 'Level', is_editable: true, default: 1 } },
      },
    },
  };

  it('Happy path: a template with an identity.name leaf edits the name by path and saves it', async () => {
    const user = userEvent.setup();
    const { fake } = await reachReview({
      [`GET /templates/${TEMPLATE_ID}`]: ok(templateDetailPayload({ fields: NAMED_FIELDS })),
      [`GET /generations/${GENERATION_ID}`]: ok({
        ...SUCCEEDED,
        values: { identity: { name: 'Brenna', level: 3 } },
        suggested_name: 'Suggested',
      }),
      [`POST /generations/${GENERATION_ID}/accept`]: ok({ sheet_id: 'sheet-9' }, 201),
    });

    const name = document.getElementById('generate-sheet-name') as HTMLInputElement;
    expect(name).toHaveValue('Brenna');
    expect(screen.queryAllByRole('textbox', { name: 'Name' })).toHaveLength(0);
    fireEvent.change(name, { target: { value: 'Strider' } });
    await user.click(screen.getByRole('button', { name: 'Save to my sheets' }));

    await waitFor(() =>
      expect(countOf(fake.requests, 'POST', `/generations/${GENERATION_ID}/accept`)).toBe(1),
    );
    const accepted = fake.requests.find((request) => request.url.endsWith('/accept'));
    const sent = JSON.parse(accepted?.body ?? '{}');
    expect(sent.sheet_name).toBe('Strider');
    expect(sent.values.identity.name).toBe('Strider');
  });

  it('Edge: an empty name field focuses the name field by its id', async () => {
    const user = userEvent.setup();
    await reachReview({
      [`GET /templates/${TEMPLATE_ID}`]: ok(templateDetailPayload({ fields: NAMED_FIELDS })),
      [`GET /generations/${GENERATION_ID}`]: ok({ ...SUCCEEDED, suggested_name: null, values: {} }),
    });
    const name = document.getElementById('generate-sheet-name') as HTMLInputElement;

    await user.click(screen.getByRole('button', { name: 'Save to my sheets' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('Give your sheet a name.');
    expect(name).toHaveFocus();
  });
});
