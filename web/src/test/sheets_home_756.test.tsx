import { describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse, Transport } from '../api/transport';
import { message, messageWith } from '../l10n/strings';
import { errorOutcome, successOutcome } from './fake_transport';
import { renderApp } from './render';

const BASE_URL = 'http://api.test';

const TEMPLATE = {
  id: 'fifth_character_v1',
  name: 'Fifth Edition',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

type Kind = 'character' | 'npc' | 'enemy';

function sheet(id: string, kind: Kind, name: string, updatedAt = '2020-03-05T12:00:00Z') {
  return {
    id,
    template_id: TEMPLATE.id,
    kind,
    name,
    data: {},
    created_at: updatedAt,
    updated_at: updatedAt,
  };
}

interface Options {
  readonly sheets?: readonly ReturnType<typeof sheet>[];
  readonly plan?: 'free' | 'paid';
  readonly used?: number;
  readonly templates?: HttpResponse;
  readonly create?: HttpResponse;
  readonly pending?: boolean;
  readonly failedList?: boolean;
}

function setup(options: Options = {}) {
  const requests: HttpRequest[] = [];
  const transport: Transport = (request) => {
    requests.push(request);
    const url = new URL(request.url);
    const path = url.pathname.replace(/^\/v1(?=\/)/, '');
    if (request.method === 'POST' && path === '/sheets') {
      if (options.pending === true) {
        return new Promise<HttpResponse>(() => undefined);
      }
      return Promise.resolve(
        options.create ?? successOutcome(sheet('new-1', 'character', 'Vex'), 201),
      );
    }
    if (path === '/sheets/owned') {
      if (options.failedList === true) {
        return Promise.resolve(errorOutcome('INTERNAL_ERROR', 'boom', 500));
      }
      const kind = url.searchParams.get('kind');
      return Promise.resolve(
        successOutcome((options.sheets ?? []).filter((entry) => entry.kind === kind)),
      );
    }
    if (path === '/me/plan') {
      return Promise.resolve(
        successOutcome({
          plan: options.plan ?? 'free',
          sheets: { character: { used: options.used ?? 0, limit: 1 } },
          llm_consent_at: null,
          llm_consent_version: null,
        }),
      );
    }
    if (path === '/templates') {
      return Promise.resolve(options.templates ?? successOutcome([TEMPLATE]));
    }
    return Promise.resolve(errorOutcome('NOT_FOUND', 'missing', 404));
  };
  renderApp('/sheets', { client: createApiClient({ baseUrl: BASE_URL, transport }) });
  return {
    user: userEvent.setup(),
    creates: () => requests.filter((request) => request.method === 'POST'),
  };
}

const nameField = () => screen.findByLabelText(message('sheet.nameLabel'));
const createButton = () => screen.getByRole('button', { name: message('sheet.create') });
const generateButton = () =>
  screen.getByRole('button', { name: new RegExp(`^${message('generate.entry')}`) });
const path = () => screen.getByTestId('location-pathname');

describe('the Sheets home start card and last edited character (LGN-756)', () => {
  it('Edge: a blank name creates nothing and says why', async () => {
    const { user, creates } = setup();

    await user.type(await nameField(), '   ');
    await user.click(createButton());

    expect(screen.getByText(message('sheet.nameRequired'))).toBeVisible();
    expect(creates()).toHaveLength(0);
  });

  it('Edge: a reached plan limit disables both ways of creating', async () => {
    const { user, creates } = setup({ used: 1 });

    await user.type(await nameField(), 'Vex');
    await waitFor(() => expect(generateButton()).toBeDisabled());
    await user.click(createButton());

    expect(creates()).toHaveLength(0);
    expect(screen.getByRole('link', { name: message('common.seePlans') })).toBeVisible();
  });

  it('Edge: a create in flight locks change template', async () => {
    const { user } = setup({ pending: true });

    await user.type(await nameField(), 'Vex{Enter}');

    expect(
      screen.getByRole('button', { name: message('sheets.startChangeTemplate') }),
    ).toHaveAttribute('aria-disabled', 'true');
  });

  it('Edge: the Free plan marks generation and offers the upgrade instead of leaving', async () => {
    const { user } = setup();
    await nameField();
    expect(await screen.findByText(message('generate.upgrade.badge'))).toBeVisible();

    await user.click(generateButton());

    expect(screen.getByRole('dialog', { name: message('generate.upgrade.title') })).toBeVisible();
    expect(path()).toHaveTextContent('/sheets');
  });

  it('Edge: only NPCs and enemies show their lists and no last edited block', async () => {
    setup({ sheets: [sheet('n-1', 'npc', 'Maren'), sheet('e-1', 'enemy', 'Troll')] });

    expect(await screen.findByRole('link', { name: 'Maren' })).toBeInTheDocument();
    expect(screen.queryByRole('region', { name: message('sheets.lastEditedLabel') })).toBeNull();
    expect(screen.queryByTestId('sheets-empty')).toBeNull();
  });

  it('Edge: an edit from an earlier year carries the year', async () => {
    setup({ sheets: [sheet('c-1', 'character', 'Brenna')] });

    expect(
      await screen.findByText(messageWith('sheets.lastEdited', { date: 'Mar 5, 2020' })),
    ).toBeVisible();
  });

  it('Edge: a template without characters is skipped for the next one that takes them', async () => {
    const monsters = { ...TEMPLATE, id: 'fifth_character_v1', name: 'Monsters', kinds: ['enemy'] };
    const other = { ...TEMPLATE, id: 'other_v1', name: 'Other System' };
    const { user, creates } = setup({ templates: successOutcome([monsters, other]) });

    expect(await screen.findByText('Other System')).toBeVisible();
    await user.type(await nameField(), 'Vex{Enter}');

    await waitFor(() => expect(creates()).toHaveLength(1));
    expect(JSON.parse(creates()[0]!.body as string)).toMatchObject({ template_id: 'other_v1' });
  });

  it('Edge: an edit from this year carries no year', async () => {
    const year = new Date().getFullYear();
    setup({ sheets: [sheet('c-1', 'character', 'Brenna', `${year}-03-05T12:00:00Z`)] });

    expect(
      await screen.findByText(messageWith('sheets.lastEdited', { date: 'Mar 5' })),
    ).toBeVisible();
  });

  it('Error: a failed list still offers the import', async () => {
    setup({ failedList: true });

    expect(await screen.findByRole('button', { name: message('catalog.import') })).toBeVisible();
    expect(screen.queryByTestId('sheets-empty')).toBeNull();
  });

  it('Error: a failed create keeps the name and shows the copy', async () => {
    const { user, creates } = setup({
      create: errorOutcome('INTERNAL_ERROR', 'boom', 500),
    });

    await user.type(await nameField(), 'Vex');
    await user.click(createButton());

    expect(await screen.findByRole('alert')).toHaveTextContent(message('api.error.serverError'));
    expect(await nameField()).toHaveValue('Vex');
    expect(creates()).toHaveLength(1);
    expect(path()).toHaveTextContent('/sheets');

    await user.click(createButton());

    await waitFor(() => expect(creates()).toHaveLength(2));
  });

  it('Error: a failed template read offers a retry and keeps the demo link', async () => {
    setup({ templates: errorOutcome('INTERNAL_ERROR', 'boom', 500) });

    const empty = await screen.findByTestId('sheets-empty');
    expect(
      await within(empty).findByRole('button', { name: message('common.retry') }),
    ).toBeVisible();
    expect(within(empty).getByRole('link', { name: message('sheets.startDemo') })).toHaveAttribute(
      'href',
      '/demo',
    );
  });

  it('Happy path: Enter creates a character from the default template and opens it', async () => {
    const { user, creates } = setup();

    await user.type(await nameField(), ' Vex {Enter}');

    await waitFor(() => expect(path()).toHaveTextContent('/sheets/new-1'));
    expect(creates()).toHaveLength(1);
    expect(JSON.parse(creates()[0]!.body as string)).toMatchObject({
      template_id: TEMPLATE.id,
      kind: 'character',
      sheet_name: 'Vex',
    });
  });

  it('Happy path: the Paid plan goes to character generation', async () => {
    const { user } = setup({ plan: 'paid' });
    await nameField();
    await waitFor(() => expect(screen.queryByText(message('generate.upgrade.badge'))).toBeNull());

    await user.click(generateButton());

    expect(path()).toHaveTextContent(`/generate/${TEMPLATE.id}`);
    expect(screen.getByTestId('location-query')).toHaveTextContent('?kind=character');
  });

  it('Edge: change template offers characters only and keeps the typed name', async () => {
    const monsters = { ...TEMPLATE, id: 'monsters_v1', name: 'Monsters', kinds: ['enemy'] };
    const { user, creates } = setup({ templates: successOutcome([TEMPLATE, monsters]) });

    await user.type(await nameField(), 'Vex');
    await user.click(screen.getByRole('button', { name: message('sheets.startChangeTemplate') }));
    const dialog = await screen.findByRole('dialog', { name: message('sheet.dialogTitle') });

    expect(within(dialog).getByLabelText(message('sheet.nameLabel'))).toHaveValue('Vex');
    expect(within(dialog).queryByText('Monsters')).toBeNull();
    expect(within(dialog).queryByText(message('kind.npc'))).toBeNull();
    expect(within(dialog).queryByText(message('kind.enemy'))).toBeNull();

    await user.click(within(dialog).getByRole('button', { name: message('sheet.create') }));

    await waitFor(() => expect(creates()).toHaveLength(1));
    expect(JSON.parse(creates()[0]!.body as string)).toMatchObject({
      kind: 'character',
      sheet_name: 'Vex',
    });
  });
});
