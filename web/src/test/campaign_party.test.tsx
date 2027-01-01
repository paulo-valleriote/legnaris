import { afterEach, describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import { focusManager } from '@tanstack/react-query';
import userEvent from '@testing-library/user-event';
import { message, messageWith } from '../l10n/strings';
import {
  CAMPAIGN_ID,
  OTHER_SHEET_ID,
  SHEET_ID,
  TEMPLATE_ID,
  TEMPLATE_NAME,
  baseRoutes,
  campaignView,
  clientFor,
  fail,
  ok,
  scripted,
} from './campaign_helpers';
import type { Route } from './campaign_helpers';
import { setViewportWidth } from './match_media';
import { renderApp } from './render';

const DETAIL = `/campaigns/${CAMPAIGN_ID}`;
const NPCS = `${DETAIL}/npcs`;
const IDS = {
  mara: '0190c5a0-0000-7000-8000-00000000e001',
  nina: '0190c5a0-0000-7000-8000-00000000e002',
  tomas: '0190c5a0-0000-7000-8000-00000000e003',
  sena: '0190c5a0-0000-7000-8000-00000000e004',
};

function member(
  username: keyof typeof IDS,
  role: 'gm' | 'player',
  characterName = '',
  owner = false,
) {
  return {
    user_id: IDS[username],
    username,
    role,
    owner,
    joined_at: '2026-11-17T10:00:00Z',
    character_name: characterName,
  };
}

const MEMBERS = [
  member('nina', 'gm'),
  member('mara', 'gm', '', true),
  member('sena', 'player'),
  member('tomas', 'player', 'Brenna'),
];

function view(viewer: 'mara' | 'nina', overrides: Record<string, unknown> = {}) {
  return campaignView({
    viewer_role: 'gm',
    viewer_owner: viewer === 'mara',
    viewer_user_id: IDS[viewer],
    members: MEMBERS,
    ...overrides,
  });
}

function npc(overrides: Record<string, unknown> = {}) {
  return {
    id: 'link-1',
    sheet_id: OTHER_SHEET_ID,
    name: 'Goblin',
    kind: 'enemy',
    owner_id: IDS.mara,
    owner_name: 'mara',
    revealed: false,
    linked_at: '2026-11-17T10:00:00Z',
    is_owner: true,
    ...overrides,
  };
}

function open(current: unknown, extra: Route[] = [], links: () => unknown[] = () => []) {
  const script = scripted([
    ...extra,
    ...baseRoutes(),
    { method: 'GET', path: DETAIL, respond: () => ok(current) },
    { method: 'GET', path: `${DETAIL}/sheets`, respond: () => ok([]) },
    { method: 'GET', path: NPCS, respond: () => ok(links()) },
    { method: 'GET', path: '/sheets/owned', respond: () => ok([]) },
  ]);
  renderApp(DETAIL, { client: clientFor(script.transport) });
  return script;
}

const more = (name: string) => ({ name: messageWith('sheets.moreFor', { name }) });
const newNpc = () => ({
  name: new RegExp(`^${message('campaign.newNpc')}( ${message('campaign.newNpcHint')})?$`),
});
const partyHeading = () => ({ name: new RegExp(`^${message('campaign.partyHeading')}`) });

async function party() {
  const list = await screen.findByRole('list', partyHeading());
  return within(list).getAllByRole('listitem');
}

describe('campaign screen: game master view (LGN-760)', () => {
  afterEach(() => {
    setViewportWidth(1280);
    focusManager.setFocused(undefined);
  });

  it('Happy path: cards put characters first and game masters last, the owner before the others', async () => {
    open(view('mara'));

    const rows = await party();

    expect(rows.map((row) => row.querySelector('.lg-campaign__member')?.textContent)).toEqual([
      'Brennatomas',
      `${message('campaign.partyNoCharacter')}sena`,
      `mara (${message('campaign.you')})${message('campaigns.owner')}`,
      `nina${message('campaigns.roleGm')}`,
    ]);
    expect(rows[1]).toHaveClass('lg-campaign__pc--empty');
    expect(rows[2]).toHaveClass('lg-campaign__pc--gm');
    expect(rows[2]).not.toHaveClass('lg-campaign__pc--empty');
  });

  it.each([
    [
      'Happy path: the owner manages players and the other game master',
      'mara' as const,
      {
        tomas: ['campaign.promote', 'campaign.remove'],
        sena: ['campaign.promote', 'campaign.remove'],
        nina: ['campaign.demote', 'campaign.remove'],
        mara: [],
      },
    ],
    [
      'Edge: another game master only removes players',
      'nina' as const,
      { tomas: ['campaign.remove'], sena: ['campaign.remove'], nina: [], mara: [] },
    ],
  ])('%s', async (_case, viewer, expected) => {
    const user = userEvent.setup();
    open(view(viewer));
    await party();

    for (const [name, actions] of Object.entries(expected)) {
      const trigger = screen.queryByRole('button', more(name));
      if (actions.length === 0) {
        expect(trigger).not.toBeInTheDocument();
        continue;
      }
      await user.click(trigger as HTMLElement);
      expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual(
        actions.map((key) => message(key as 'campaign.remove')),
      );
      await user.keyboard('{Escape}');
    }
  });

  it('Edge: after a removal by keyboard, focus moves to the party heading', async () => {
    const user = userEvent.setup();
    let removed = false;
    const after = () => (removed ? view('mara', { members: MEMBERS.slice(0, 3) }) : view('mara'));
    open(view('mara'), [
      { method: 'GET', path: DETAIL, respond: () => ok(after()) },
      {
        method: 'POST',
        path: `${DETAIL}/members/${IDS.tomas}/remove`,
        respond: () => {
          removed = true;
          return ok(after());
        },
      },
    ]);
    await party();

    screen.getByRole('button', more('tomas')).focus();
    await user.keyboard('{Enter}{ArrowDown}{Enter}');
    const dialog = await screen.findByRole('dialog');
    within(dialog)
      .getByRole('button', { name: message('campaign.removeConfirm') })
      .focus();
    await user.keyboard('{Enter}');

    await waitFor(() => expect(screen.queryByText('Brenna')).not.toBeInTheDocument());
    await waitFor(() =>
      expect(screen.getByRole('heading', partyHeading()).parentElement).toHaveFocus(),
    );
  });

  it('Happy path: revealing by keyboard moves the tile across and keeps focus on it', async () => {
    const user = userEvent.setup();
    let revealed = false;
    open(
      view('mara'),
      [
        {
          method: 'PUT',
          path: `${NPCS}/${OTHER_SHEET_ID}/reveal`,
          respond: () => {
            revealed = true;
            return ok(npc({ revealed: true }));
          },
        },
      ],
      () => [npc({ revealed })],
    );
    const hidden = await screen.findByRole('list', {
      name: new RegExp(`^${message('campaign.hiddenHeading')}`),
    });

    within(hidden)
      .getByRole('button', {
        name: messageWith('campaign.revealNpcAccessible', { name: 'Goblin' }),
      })
      .focus();
    await user.keyboard('{Enter}');

    const visible = await screen.findByRole('list', {
      name: new RegExp(`^${message('campaign.visibleHeading')}`),
    });
    await waitFor(() =>
      expect(
        within(visible).getByRole('button', {
          name: messageWith('campaign.hideNpcAccessible', { name: 'Goblin' }),
        }),
      ).toHaveFocus(),
    );
  });

  it('Edge: a failed reveal does not take focus when the NPC is revealed later', async () => {
    const user = userEvent.setup();
    let revealed = false;
    open(
      view('mara'),
      [
        {
          method: 'PUT',
          path: `${NPCS}/${OTHER_SHEET_ID}/reveal`,
          respond: () => fail('INTERNAL', 500),
        },
      ],
      () => [npc({ revealed })],
    );

    await user.click(
      await screen.findByRole('button', {
        name: messageWith('campaign.revealNpcAccessible', { name: 'Goblin' }),
      }),
    );
    await screen.findByRole('alert');
    (document.activeElement as HTMLElement).blur();
    revealed = true;
    focusManager.setFocused(false);
    focusManager.setFocused(true);

    const hide = await screen.findByRole('button', {
      name: messageWith('campaign.hideNpcAccessible', { name: 'Goblin' }),
    });
    expect(hide).not.toHaveFocus();
  });

  it('Edge: the dialog opened before the template arrives returns focus on close', async () => {
    const user = userEvent.setup();
    let release = () => {};
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    open(view('mara'), [
      {
        method: 'GET',
        path: `/templates/${TEMPLATE_ID}`,
        respond: async () => {
          await held;
          return ok({
            id: TEMPLATE_ID,
            name: TEMPLATE_NAME,
            default: true,
            kinds: ['npc'],
            fields: {},
          });
        },
      },
    ]);

    const trigger = await screen.findByRole('button', newNpc());
    await user.click(trigger);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    release();
    await screen.findByLabelText(message('sheet.nameLabel'));
    await user.keyboard('{Escape}');

    expect(trigger).toHaveFocus();
  });

  it('Edge: the link part is disabled while a sheet is being created', async () => {
    const user = userEvent.setup();
    open(view('mara'), [
      {
        method: 'GET',
        path: `/templates/${TEMPLATE_ID}`,
        respond: () =>
          ok({ id: TEMPLATE_ID, name: TEMPLATE_NAME, default: true, kinds: ['npc'], fields: {} }),
      },
      {
        method: 'GET',
        path: '/sheets/owned',
        respond: () =>
          ok([
            {
              id: SHEET_ID,
              name: 'Spare',
              template_id: TEMPLATE_ID,
              kind: 'npc',
              data: {},
              created_at: '2026-11-17T10:00:00Z',
              updated_at: '2026-11-17T10:00:00Z',
            },
          ]),
      },
      { method: 'POST', path: '/sheets', respond: () => new Promise<never>(() => {}) },
    ]);

    await user.click(await screen.findByRole('button', newNpc()));
    const dialog = await screen.findByRole('dialog');
    const link = await within(dialog).findByRole('button', { name: message('campaign.npcLink') });
    expect(link).toBeEnabled();
    await user.type(within(dialog).getByLabelText(message('sheet.nameLabel')), 'Ghoul');
    await user.click(within(dialog).getByRole('button', { name: message('sheet.create') }));

    expect(link).toBeDisabled();
  });

  const npcTemplate = {
    id: TEMPLATE_ID,
    name: TEMPLATE_NAME,
    default: true,
    kinds: ['npc'],
    fields: {},
  };
  const spare = {
    id: SHEET_ID,
    name: 'Spare',
    template_id: TEMPLATE_ID,
    kind: 'npc',
    data: {},
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
  };
  const dialogRoutes: Route[] = [
    { method: 'GET', path: `/templates/${TEMPLATE_ID}`, respond: () => ok(npcTemplate) },
    { method: 'GET', path: '/sheets/owned', respond: () => ok([spare]) },
  ];

  it('Edge: a sheet cannot be created while another is being linked', async () => {
    const user = userEvent.setup();
    open(view('mara'), [
      ...dialogRoutes,
      { method: 'PUT', path: NPCS, respond: () => new Promise<never>(() => {}) },
    ]);

    await user.click(await screen.findByRole('button', newNpc()));
    const dialog = await screen.findByRole('dialog');
    await user.type(await within(dialog).findByLabelText(message('sheet.nameLabel')), 'Ghoul');
    const create = within(dialog).getByRole('button', { name: message('sheet.create') });
    expect(create).toBeEnabled();
    await user.click(
      await within(dialog).findByRole('button', { name: message('campaign.npcLink') }),
    );

    expect(create).toBeDisabled();
  });

  it('Error: a created NPC that fails to link can be retried from the same dialog', async () => {
    const user = userEvent.setup();
    const script = open(view('mara'), [
      ...dialogRoutes,
      {
        method: 'POST',
        path: '/sheets',
        respond: () => ({ status: 201, body: JSON.stringify({ data: spare }) }),
      },
      { method: 'PUT', path: NPCS, respond: () => fail('INTERNAL', 500) },
    ]);

    await user.click(await screen.findByRole('button', newNpc()));
    const dialog = await screen.findByRole('dialog');
    await user.type(await within(dialog).findByLabelText(message('sheet.nameLabel')), 'Spare');
    await user.click(within(dialog).getByRole('button', { name: message('sheet.create') }));
    await user.click(
      await within(dialog).findByRole('button', { name: message('campaign.createLinkRetry') }),
    );

    await waitFor(() => expect(script.calls('PUT', NPCS)).toHaveLength(2));
    expect(script.calls('POST', '/sheets')).toHaveLength(1);
  });

  it('Edge: a promoted and demoted player does not get the unlinked character back', async () => {
    const user = userEvent.setup();
    let characterName = 'Brenna';
    let role: 'gm' | 'player' = 'player';
    const current = () =>
      view('mara', {
        members: [member('mara', 'gm', '', true), member('tomas', role, characterName)],
      });
    const change = (next: 'gm' | 'player') => () => {
      role = next;
      characterName = '';
      return ok(current());
    };
    const script = scripted([
      ...baseRoutes(),
      { method: 'GET', path: DETAIL, respond: () => ok(current()) },
      {
        method: 'GET',
        path: `${DETAIL}/sheets`,
        respond: () =>
          ok(
            characterName === ''
              ? []
              : [
                  {
                    id: SHEET_ID,
                    name: characterName,
                    template_id: TEMPLATE_ID,
                    owner_id: IDS.tomas,
                    updated_at: '2026-11-17T10:00:00Z',
                  },
                ],
          ),
      },
      { method: 'GET', path: NPCS, respond: () => ok([]) },
      { method: 'POST', path: `${DETAIL}/members/${IDS.tomas}/promote`, respond: change('gm') },
      { method: 'POST', path: `${DETAIL}/members/${IDS.tomas}/demote`, respond: change('player') },
    ]);
    renderApp(DETAIL, { client: clientFor(script.transport) });

    await screen.findByRole('link', { name: /Brenna/ });
    await user.click(screen.getByRole('button', more('tomas')));
    await user.click(screen.getByRole('menuitem', { name: message('campaign.promote') }));
    await screen.findByText(message('campaigns.roleGm'));
    await user.click(screen.getByRole('button', more('tomas')));
    await user.click(screen.getByRole('menuitem', { name: message('campaign.demote') }));

    expect(await screen.findByText(message('campaign.partyNoCharacter'))).toBeInTheDocument();
    expect(screen.queryByText('Brenna')).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /Brenna/ })).not.toBeInTheDocument();
  });

  it('Edge: a late link response leaves a reopened dialog open', async () => {
    const user = userEvent.setup();
    let finish: () => void = () => {};
    open(view('mara'), [
      ...dialogRoutes,
      {
        method: 'PUT',
        path: NPCS,
        respond: () =>
          new Promise((resolve) => {
            finish = () => resolve(ok(npc({ sheet_id: SHEET_ID, name: 'Spare' })));
          }),
      },
    ]);

    await user.click(await screen.findByRole('button', newNpc()));
    await user.click(
      await within(await screen.findByRole('dialog')).findByRole('button', {
        name: message('campaign.npcLink'),
      }),
    );
    await user.keyboard('{Escape}');
    await user.click(screen.getByRole('button', newNpc()));
    const reopened = await screen.findByRole('dialog');
    finish();

    await screen.findByText(message('campaign.npcLinked'));
    expect(reopened).toBeInTheDocument();
  });

  it('Edge: only an own link has a menu, and unlinking it moves focus to the hidden heading', async () => {
    const user = userEvent.setup();
    let unlinked = false;
    const other = npc({ id: 'link-2', sheet_id: SHEET_ID, name: 'Warden', is_owner: false });
    open(
      view('mara'),
      [
        {
          method: 'DELETE',
          path: `${NPCS}/${OTHER_SHEET_ID}`,
          respond: () => {
            unlinked = true;
            return { status: 204, body: '' };
          },
        },
      ],
      () => (unlinked ? [other] : [npc(), other]),
    );

    await user.click(await screen.findByRole('button', more('Goblin')));
    expect(screen.queryByRole('button', more('Warden'))).not.toBeInTheDocument();
    await user.click(screen.getByRole('menuitem', { name: message('campaign.unlinkAction') }));

    await waitFor(() => expect(screen.queryByText('Goblin')).not.toBeInTheDocument());
    await waitFor(() =>
      expect(
        screen.getByRole('heading', {
          name: new RegExp(`^${message('campaign.hiddenHeading')}`),
        }).parentElement,
      ).toHaveFocus(),
    );
  });

  it('Edge: a campaign being deleted does not offer a new NPC', async () => {
    open(view('mara', { status: 'deleting' }));

    expect(await screen.findByRole('button', newNpc())).toBeDisabled();
  });

  it.each([
    ['Happy path: on a phone the new NPC dialog rises from the bottom', 390, true],
    ['Edge: on a wide screen it is centred', 1280, false],
  ])('%s', async (_name, width, bottom) => {
    setViewportWidth(width);
    const user = userEvent.setup();
    open(view('mara'));

    await user.click(await screen.findByRole('button', newNpc()));
    const dialog = await screen.findByRole('dialog', { name: message('campaign.newNpc') });

    expect(dialog.parentElement?.classList.contains('lg-dialog__scrim--bottom')).toBe(bottom);
  });

  it.each([
    ['Edge: one template needs no choice', [TEMPLATE_ID]],
    ['Happy path: several templates add a Template field', [TEMPLATE_ID, 'spare_v1']],
  ])('%s', async (_name, templateIds) => {
    const user = userEvent.setup();
    const detail = (id: string, name: string) => ({
      id,
      name,
      default: true,
      kinds: ['npc', 'enemy'],
      fields: {},
    });
    open(view('mara', { template_ids: templateIds }), [
      {
        method: 'GET',
        path: `/templates/${TEMPLATE_ID}`,
        respond: () => ok(detail(TEMPLATE_ID, TEMPLATE_NAME)),
      },
      {
        method: 'GET',
        path: '/templates/spare_v1',
        respond: () => ok(detail('spare_v1', 'Spare')),
      },
    ]);

    await user.click(await screen.findByRole('button', newNpc()));
    const dialog = await screen.findByRole('dialog', { name: message('campaign.newNpc') });
    await within(dialog).findByLabelText(message('sheet.nameLabel'));

    if (templateIds.length === 1) {
      expect(
        within(dialog).queryByLabelText(message('sheet.templateLabel')),
      ).not.toBeInTheDocument();
      return;
    }
    const field = await within(dialog).findByLabelText(message('sheet.templateLabel'));
    await user.selectOptions(field, 'spare_v1');
    expect(field).toHaveValue('spare_v1');
  });
});
