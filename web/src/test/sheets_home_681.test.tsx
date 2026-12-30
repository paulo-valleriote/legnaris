import { describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse, Transport } from '../api/transport';
import { message, messageWith } from '../l10n/strings';
import { errorOutcome, successOutcome } from './fake_transport';
import { renderApp } from './render';

const BASE_URL = 'http://api.test';
const PLAN_PATH = '/me/plan';
const TEMPLATES_PATH = '/templates';

interface Fixture {
  readonly id: string;
  readonly name: string;
  readonly kind: 'character' | 'npc' | 'enemy';
  readonly templateId?: string;
  readonly summary?: string;
}

const CHARACTER: Fixture = {
  id: 'c-ysolde',
  name: 'Ysolde Ashgrave',
  kind: 'character',
  templateId: 'dnd5e',
  summary: 'Cleric 3',
};

const NPC: Fixture = {
  id: 'n-mira',
  name: 'Mira Vossel',
  kind: 'npc',
  templateId: 'fifth_stat_block_v1',
  summary: 'CR 1/4',
};

const LATEST: Fixture = {
  id: 'c-latest',
  name: 'Brannor Flint',
  kind: 'character',
  templateId: 'dnd5e',
  summary: 'Fighter 5',
};

function wire(sheet: Fixture) {
  return {
    id: sheet.id,
    template_id: sheet.templateId ?? 'dnd5e',
    kind: sheet.kind,
    name: sheet.name,
    data: {},
    ...(sheet.summary === undefined ? {} : { summary: sheet.summary }),
    created_at: '2026-10-01T10:00:00Z',
    updated_at: '2026-10-05T10:00:00Z',
  };
}

function planWith(
  sheets: Partial<Record<'character' | 'npc' | 'enemy', { used: number; limit: number }>>,
  extra: Record<string, unknown> = {},
) {
  return {
    plan: 'free',
    sheets,
    llm_consent_at: null,
    llm_consent_version: null,
    ...extra,
  };
}

const TEMPLATE_CATALOG = [
  {
    id: 'dnd5e',
    name: 'Dungeons & Dragons 5e',
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
];

const TEMPLATE_DETAIL = {
  id: 'dnd5e',
  name: 'Dungeons & Dragons 5e',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

interface ScriptOptions {
  readonly sheets?: readonly Fixture[];
  readonly plan?: HttpResponse | Record<string, unknown>;
  readonly templates?: HttpResponse;
  readonly templateDetail?: (id: string) => HttpResponse;
  readonly deleteResponse?: HttpResponse;
}

function asOutcome(value: HttpResponse | Record<string, unknown>): HttpResponse {
  if ('status' in value && 'body' in value) {
    return value as HttpResponse;
  }
  return successOutcome(value);
}

function scripted(options: ScriptOptions = {}) {
  const sheets = options.sheets ?? [LATEST, CHARACTER, NPC];
  const requests: HttpRequest[] = [];
  const transport: Transport = (request) => {
    requests.push(request);
    const url = new URL(request.url);
    const path = url.pathname.replace(/^\/v1(?=\/)/, '');
    if (request.method === 'DELETE') {
      return Promise.resolve(options.deleteResponse ?? { status: 204, body: '' });
    }
    if (path === '/sheets/owned') {
      const kind = url.searchParams.get('kind');
      return Promise.resolve(
        successOutcome(sheets.filter((sheet) => sheet.kind === kind).map(wire)),
      );
    }
    if (path === PLAN_PATH) {
      return Promise.resolve(
        asOutcome(options.plan ?? planWith({ character: { used: 1, limit: 1 } })),
      );
    }
    if (path === TEMPLATES_PATH) {
      return Promise.resolve(options.templates ?? successOutcome(TEMPLATE_CATALOG));
    }
    if (path.startsWith(`${TEMPLATES_PATH}/`)) {
      const id = decodeURIComponent(path.slice(TEMPLATES_PATH.length + 1));
      return Promise.resolve(
        options.templateDetail?.(id) ??
          (id === 'dnd5e'
            ? successOutcome(TEMPLATE_DETAIL)
            : errorOutcome('NOT_FOUND', 'missing', 404)),
      );
    }
    return Promise.resolve(errorOutcome('NOT_FOUND', 'missing', 404));
  };
  return {
    requests,
    client: createApiClient({ baseUrl: BASE_URL, transport }),
    planReads: () =>
      requests.filter((request) => new URL(request.url).pathname.endsWith(PLAN_PATH)).length,
    detailReads: (id: string) =>
      requests.filter((request) => request.url.endsWith(`${TEMPLATES_PATH}/${id}`)).length,
  };
}

function group(kind: 'character' | 'npc' | 'enemy') {
  return screen.getByRole('region', {
    name: message(
      kind === 'character'
        ? 'sheet.ownCharacters'
        : kind === 'npc'
          ? 'sheet.ownNpcs'
          : 'sheet.ownEnemies',
    ),
  });
}

describe('the Sheets home groups and plan count (LGN-681)', () => {
  it('Edge: an empty list shows the empty state and no groups', async () => {
    const script = scripted({ sheets: [], plan: planWith({ character: { used: 0, limit: 1 } }) });
    renderApp('/sheets', { client: script.client });

    expect(await screen.findByTestId('sheets-empty')).toBeInTheDocument();
    expect(screen.queryByRole('region', { name: message('sheet.ownCharacters') })).toBeNull();
    expect(screen.queryByText(/of 1/)).toBeNull();
  });

  it('Edge: a group at its plan limit shows the full count', async () => {
    const script = scripted({ plan: planWith({ character: { used: 10, limit: 10 } }) });
    renderApp('/sheets', { client: script.client });

    expect(await within(await findGroup('character')).findByText('10 of 10')).toBeVisible();
  });

  it('Edge: no pending generation shows no pending notice', async () => {
    const script = scripted({
      plan: planWith({ character: { used: 1, limit: 1 } }, { pending_generation_id: null }),
    });
    renderApp('/sheets', { client: script.client });

    await screen.findByText(CHARACTER.name);
    expect(screen.queryByText('A generated NPC is ready')).toBeNull();
    expect(script.requests.some((request) => request.url.includes('/generations/'))).toBe(false);
  });

  it('Edge: an empty summary drops the separator and keeps the template name', async () => {
    const script = scripted({
      sheets: [LATEST, { ...CHARACTER, summary: '' }],
      plan: planWith({ character: { used: 1, limit: 1 } }),
    });
    renderApp('/sheets', { client: script.client });

    const row = await within(await findGroup('character')).findByText('Dungeons & Dragons 5e');
    expect(row.textContent).toBe('Dungeons & Dragons 5e');
    expect(row.textContent).not.toContain(message('catalog.templateNoticeSeparator'));
  });

  it('Edge: an absent summary shows only the template name', async () => {
    const script = scripted({
      sheets: [LATEST, { ...CHARACTER, summary: undefined }],
      plan: planWith({ character: { used: 1, limit: 1 } }),
    });
    renderApp('/sheets', { client: script.client });

    expect(
      await within(await findGroup('character')).findByText('Dungeons & Dragons 5e'),
    ).toBeVisible();
  });

  it('Edge: an unknown template falls back to its id and is fetched once per distinct id', async () => {
    const retired: Fixture[] = [
      { ...LATEST, templateId: 'fantasy_v1' },
      { ...CHARACTER, id: 'c-1', templateId: 'fantasy_v1' },
      { ...CHARACTER, id: 'c-2', templateId: 'fantasy_v1', name: 'Second' },
    ];
    const script = scripted({
      sheets: retired,
      plan: planWith({ character: { used: 2, limit: 10 } }),
      templateDetail: () => errorOutcome('NOT_FOUND', 'missing', 404),
    });
    renderApp('/sheets', { client: script.client });

    expect(
      await within(await findGroup('character')).findAllByText(
        new RegExp(`^fantasy_v1${escapeForRegExp(message('catalog.templateNoticeSeparator'))}`),
      ),
    ).toHaveLength(2);
    await waitFor(() => expect(script.detailReads('fantasy_v1')).toBeGreaterThan(0));
    expect(script.detailReads('fantasy_v1')).toBe(1);
  });

  it('Error: an unavailable plan lists the sheets without any count', async () => {
    const script = scripted({
      plan: errorOutcome('INTERNAL_ERROR', 'boom', 500),
    });
    renderApp('/sheets', { client: script.client });

    expect(await within(await findGroup('character')).findByText(CHARACTER.name)).toBeVisible();
    expect(screen.queryByText(/of \d+/)).toBeNull();
  });

  it('Edge: a non-positive limit shows a plain sheet count, never "of 0"', async () => {
    const script = scripted({
      sheets: [LATEST, CHARACTER, { ...CHARACTER, id: 'c-2', name: 'Second' }],
      plan: planWith({ character: { used: 2, limit: 0 } }),
    });
    renderApp('/sheets', { client: script.client });

    const characters = await findGroup('character');
    expect(await within(characters).findByText('2 sheets')).toBeVisible();
    expect(characters).not.toHaveTextContent(/of 0/);
  });

  it('Edge: a single character shows the count on the last edited block', async () => {
    const script = scripted({
      sheets: [CHARACTER],
      plan: planWith({ character: { used: 1, limit: 0 } }),
    });
    renderApp('/sheets', { client: script.client });

    const resume = await screen.findByRole('region', {
      name: message('sheets.lastEditedLabel'),
    });
    expect(await within(resume).findByText('1 sheet')).toBeVisible();
    expect(screen.queryByRole('region', { name: message('sheet.ownCharacters') })).toBeNull();
  });

  it('Edge: a kind missing from the plan shows no count', async () => {
    const script = scripted({ plan: planWith({ character: { used: 1, limit: 1 } }) });
    renderApp('/sheets', { client: script.client });

    const npcs = await findGroup('npc');
    expect(within(npcs).queryByText(/of|sheets?$/)).toBeNull();
  });

  it('Happy path: groups show name, template and summary, and each row opens its sheet', async () => {
    const script = scripted({
      plan: planWith({ character: { used: 1, limit: 10 }, npc: { used: 1, limit: 50 } }),
    });
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    expect(await within(await findGroup('character')).findByText('1 of 10')).toBeVisible();
    expect(within(group('npc')).getByText('1 of 50')).toBeVisible();
    expect(
      within(group('character')).getByText(
        `Dungeons & Dragons 5e${message('catalog.templateNoticeSeparator')}Cleric 3`,
      ),
    ).toBeVisible();

    await user.click(screen.getByRole('link', { name: CHARACTER.name }));
    await waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent(`/sheets/${CHARACTER.id}`),
    );
  });

  it('Happy path: deleting a sheet refreshes the plan count', async () => {
    const script = scripted({ plan: planWith({ character: { used: 1, limit: 10 } }) });
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    await user.click(
      await screen.findByRole('button', {
        name: messageWith('sheets.moreFor', { name: CHARACTER.name }),
      }),
    );
    await user.click(screen.getByRole('menuitem', { name: message('sheet.ownDelete') }));
    const dialog = screen.getByRole('dialog', { name: message('sheet.ownDeleteTitle') });
    const before = script.planReads();
    await user.click(
      within(dialog).getByRole('button', { name: message('sheet.ownDeleteConfirm') }),
    );

    await waitFor(() => expect(script.planReads()).toBeGreaterThan(before));
  });
});

async function findGroup(kind: 'character' | 'npc' | 'enemy') {
  const name = message(
    kind === 'character'
      ? 'sheet.ownCharacters'
      : kind === 'npc'
        ? 'sheet.ownNpcs'
        : 'sheet.ownEnemies',
  );
  return screen.findByRole('region', { name });
}

function escapeForRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}
