import { setViewportWidth } from './match_media';
import { openTabHolding } from './preset_tabs';
import { describe, expect, it } from 'vitest';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient } from '@tanstack/react-query';
import { createApiClient } from '../api/client';
import { message } from '../l10n/strings';
import { BASE_URL, countOf, ok, planWith, routed } from './generate_fixtures';
import type { Responder } from './generate_fixtures';
import { renderApp } from './render';
import {
  FIFTH_CHARACTER_TEMPLATE_ID,
  FIFTH_STAT_BLOCK_TEMPLATE_ID,
  fifthCharacterSheetData,
  fifthCharacterTemplatePayload,
  fifthStatBlockSheetData,
  fifthStatBlockTemplatePayload,
} from './fifth_fixtures';

const GENERATION_ID = 'gen-fifth';

function reviewFor(kind: 'character' | 'npc' | 'enemy') {
  const character = kind === 'character';
  const templateId = character ? FIFTH_CHARACTER_TEMPLATE_ID : FIFTH_STAT_BLOCK_TEMPLATE_ID;
  const payload = character ? fifthCharacterTemplatePayload() : fifthStatBlockTemplatePayload();
  const values = character ? fifthCharacterSheetData() : fifthStatBlockSheetData();
  const routes: Record<string, Responder> = {
    [`GET /templates/${templateId}`]: ok(payload),
    'GET /me/plan': ok(planWith()),
    [`GET /generations/${GENERATION_ID}`]: ok({
      id: GENERATION_ID,
      status: 'succeeded',
      kind,
      template_id: templateId,
      values,
      suggested_name: 'Suggested',
      created_at: '2026-11-14T10:00:00Z',
    }),
    [`POST /generations/${GENERATION_ID}/accept`]: ok({ sheet_id: 'sheet-9' }, 201),
    [`POST /templates/${templateId}/preview`]: ok({}),
  };
  const fake = routed(routes);
  const client = createApiClient({ baseUrl: BASE_URL, transport: fake.transport });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  renderApp(`/generate/${templateId}?kind=${kind}`, {
    client,
    queryClient,
    routeState: { generationId: GENERATION_ID },
  });
  return { fake, templateId };
}

function acceptBody(fake: ReturnType<typeof routed>): Record<string, unknown> {
  const request = fake.requests.find((entry) => entry.url.endsWith('/accept'));
  return JSON.parse(request?.body ?? '{}');
}

async function saveButton() {
  return screen.findByRole('button', { name: message('generate.accept') });
}

describe.each([
  ['character', 'Brenna'],
  ['npc', 'Gray Ooze'],
  ['enemy', 'Gray Ooze'],
] as const)('review of a 5E %s draft named %s (LGN-673)', (kind, name) => {
  it('Happy path: the preset header shows the name and the review is editable', async () => {
    reviewFor(kind);

    const header = await screen.findByTestId('sheet-name');
    expect(header).toHaveTextContent(name);
  });

  it('Edge: a phone review never opens the grouped ability panel', async () => {
    setViewportWidth(390);
    const user = userEvent.setup();
    reviewFor(kind);
    await screen.findByTestId('sheet-name');
    openTabHolding('abilities.strength.score');

    await user.click(
      document.querySelector<HTMLElement>('[data-edit-path="abilities.strength.score"]')!,
    );

    expect(
      screen.queryByRole('dialog', { name: message('preset.abilities.panel') }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: a name edited in the header is the sheet name on save', async () => {
    const user = userEvent.setup();
    const { fake } = reviewFor(kind);
    await screen.findByTestId('sheet-name');

    await user.click(within(screen.getByTestId('sheet-name')).getByRole('button'));
    const input = within(screen.getByTestId('sheet-name')).getByRole('textbox');
    await user.clear(input);
    await user.type(input, 'Strider');
    await user.keyboard('{Enter}');
    await user.click(await saveButton());

    await waitFor(() =>
      expect(countOf(fake.requests, 'POST', `/generations/${GENERATION_ID}/accept`)).toBe(1),
    );
    expect(acceptBody(fake).sheet_name).toBe('Strider');
  });

  it('Edge: an empty name makes no request, asks for a name and opens the name editor', async () => {
    const user = userEvent.setup();
    const { fake } = reviewFor(kind);
    await screen.findByTestId('sheet-name');

    await user.click(within(screen.getByTestId('sheet-name')).getByRole('button'));
    const input = within(screen.getByTestId('sheet-name')).getByRole('textbox');
    await user.clear(input);
    await user.keyboard('{Enter}');
    await user.click(await saveButton());

    expect(await screen.findByRole('alert')).toHaveTextContent(
      message('generate.sheetNameRequired'),
    );
    expect(countOf(fake.requests, 'POST', `/generations/${GENERATION_ID}/accept`)).toBe(0);
    await waitFor(() =>
      expect(within(screen.getByTestId('sheet-name')).getByRole('textbox')).toHaveFocus(),
    );
  });

  it('Edge: no reset, roll mode, roll button or pending card is drawn on any tab', async () => {
    const user = userEvent.setup();
    reviewFor(kind);
    await screen.findByTestId('sheet-name');
    const tabs = screen.queryAllByRole('tab');
    const targets = tabs.length === 0 ? [undefined] : tabs;

    for (const tab of targets) {
      if (tab !== undefined) {
        await user.click(tab);
      }
      expect(screen.queryByTestId('sheet-reset-actions')).toBeNull();
      expect(screen.queryByTestId('compose-roll-mode')).toBeNull();
      expect(screen.queryByTestId('sheet-more-roll')).toBeNull();
      expect(screen.queryByRole('button', { name: /^Roll/ })).toBeNull();
      expect(document.querySelector('.lg-pending-card')).toBeNull();
    }
  });
});

describe('review of a 5E character (LGN-673)', () => {
  it('Happy path: the review opens on the preset default tab', async () => {
    reviewFor('character');

    const selected = await screen.findAllByRole('tab', { selected: true });

    expect(selected[0]).toHaveTextContent(message('sheet.tabs.overview'));
  });

  it('Happy path: edits made on two different tabs are both in the accept body', async () => {
    const user = userEvent.setup();
    const { fake } = reviewFor('character');
    await screen.findByTestId('sheet-name');

    await user.click(screen.getByRole('tab', { name: message('sheet.tabs.bio') }));
    fireEvent.change(screen.getByRole('textbox', { name: 'Species' }), {
      target: { value: 'Elf' },
    });
    await user.click(screen.getByRole('tab', { name: message('sheet.tabs.gear') }));
    fireEvent.change(screen.getByRole('textbox', { name: 'Gold pieces' }), {
      target: { value: '42' },
    });
    await user.click(await saveButton());

    await waitFor(() =>
      expect(countOf(fake.requests, 'POST', `/generations/${GENERATION_ID}/accept`)).toBe(1),
    );
    const values = acceptBody(fake).values as {
      identity: { species: string };
      coins: { gp: number };
    };
    expect(values.identity.species).toBe('Elf');
    expect(values.coins.gp).toBe(42);
  });
});
