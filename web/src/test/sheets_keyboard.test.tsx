import { describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { HttpRequest, Transport } from '../api/transport';
import type { TemplateSummary } from '../api/models/template';
import { message } from '../l10n/strings';
import { errorOutcome, successOutcome, withPlanUsage } from './fake_transport';
import { renderApp } from './render';

const BASE_URL = 'http://api.test';

const TEMPLATES: readonly TemplateSummary[] = [
  {
    id: 'dnd5e',
    name: 'Dungeons & Dragons 5e',
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
  {
    id: 'pbta',
    name: 'Powered by the Apocalypse',
    default: false,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
];

const OWNED = {
  id: 'c-1',
  template_id: 'dnd5e',
  kind: 'character',
  name: 'Brenna',
  data: {},
  created_at: '2026-10-01T10:00:00Z',
  updated_at: '2026-10-05T10:00:00Z',
};

const FOCUSABLE_SELECTOR =
  'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

function pathOf(request: HttpRequest): string {
  return new URL(request.url).pathname.replace(/^\/v1(?=\/)/, '');
}

function scripted() {
  const requests: HttpRequest[] = [];
  const transport: Transport = (request) => {
    requests.push(request);
    const path = pathOf(request);
    if (path === '/templates') {
      return Promise.resolve(successOutcome(TEMPLATES));
    }
    if (path.startsWith('/templates/')) {
      return Promise.resolve(
        successOutcome({
          id: 'dnd5e',
          name: 'Dungeons & Dragons 5e',
          default: true,
          kinds: ['character', 'npc', 'enemy'],
          fields: {},
        }),
      );
    }
    if (path === '/sheets/owned') {
      const isCharacter = new URL(request.url).searchParams.get('kind') === 'character';
      return Promise.resolve(successOutcome(isCharacter ? [OWNED] : []));
    }
    return Promise.resolve(errorOutcome('NOT_FOUND', 'missing', 404));
  };
  return {
    requests,
    client: createApiClient({ baseUrl: BASE_URL, transport: withPlanUsage(transport) }),
  };
}

async function openSurface() {
  const script = scripted();
  const user = userEvent.setup();
  renderApp('/sheets', { client: script.client });

  const trigger = (await screen.findAllByRole('button', { name: message('sheets.newSheet') }))[0];
  await user.click(trigger);
  const dialog = await screen.findByRole('dialog', { name: message('sheet.dialogTitle') });
  await waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true));

  return { script, user, trigger, dialog };
}

describe('Sheets keyboard and navigation', () => {
  it('Happy path: opening New sheet moves focus into the modal', async () => {
    const { dialog } = await openSurface();

    expect(dialog).toBeInTheDocument();
    expect(dialog.contains(document.activeElement)).toBe(true);
  });

  it('Happy path: Esc closes the modal, returns focus to the trigger and sends no create request', async () => {
    const { script, user, trigger } = await openSurface();
    const requestsBefore = script.requests.length;

    await user.keyboard('{Escape}');

    await waitFor(() =>
      expect(screen.queryByRole('dialog', { name: message('sheet.dialogTitle') })).toBeNull(),
    );
    expect(trigger).toHaveFocus();
    expect(script.requests.slice(requestsBefore).filter((r) => r.method === 'POST')).toHaveLength(
      0,
    );
    expect(screen.getByTestId('location-query')).toBeEmptyDOMElement();
  });

  it('Happy path: the cancel action closes the modal and returns focus to the trigger', async () => {
    const { user, trigger, dialog } = await openSurface();

    await user.click(within(dialog).getByRole('button', { name: message('common.cancel') }));

    await waitFor(() =>
      expect(screen.queryByRole('dialog', { name: message('sheet.dialogTitle') })).toBeNull(),
    );
    expect(trigger).toHaveFocus();
  });

  it('Edge: focus stays trapped inside the modal', async () => {
    const { user, dialog } = await openSurface();

    const bound = dialog.querySelectorAll(FOCUSABLE_SELECTOR).length + 2;
    for (let step = 0; step < bound; step += 1) {
      await user.tab();
      expect(dialog.contains(document.activeElement)).toBe(true);
    }
    for (let step = 0; step < bound; step += 1) {
      await user.tab({ shift: true });
      expect(dialog.contains(document.activeElement)).toBe(true);
    }
  });
});
