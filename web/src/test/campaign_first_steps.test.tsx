import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { focusManager } from '@tanstack/react-query';
import { hasNoPlayers } from '../campaign/campaign_view';
import { inviteLink } from '../campaign/invite_panel';
import { message, messageWith } from '../l10n/strings';
import {
  CAMPAIGN_ID,
  MEMBER_ID,
  OTHER_SHEET_ID,
  PLAYER_ID,
  TEMPLATE_ID,
  baseRoutes,
  campaignView,
  clientFor,
  fail,
  ok,
  scripted,
} from './campaign_helpers';
import type { Route } from './campaign_helpers';
import { renderApp } from './render';

const DETAIL = `/campaigns/${CAMPAIGN_ID}`;
const NPCS = `${DETAIL}/npcs`;
const CODE = 'AbC123-_xyz';
const NEXT_CODE = 'fresh-code';
const GM_ID = '0190c5a0-0000-7000-8000-00000000c006';

function member(id: string, username: string, role: 'gm' | 'player', owner = false) {
  return {
    user_id: id,
    username,
    role,
    owner,
    joined_at: '2026-11-17T10:00:00Z',
    character_name: '',
  };
}

const OWNER = member(MEMBER_ID, 'mara', 'gm', true);
const PLAYER = member(PLAYER_ID, 'tomas', 'player');
const OTHER_GM = member(GM_ID, 'nina', 'gm');

function view(members: unknown[], overrides: Record<string, unknown> = {}) {
  return campaignView({
    viewer_user_id: MEMBER_ID,
    invite_code: CODE,
    members,
    ...overrides,
  });
}

const GOBLIN = {
  id: 'link-1',
  sheet_id: OTHER_SHEET_ID,
  name: 'Goblin',
  kind: 'enemy',
  owner_id: MEMBER_ID,
  owner_name: 'mara',
  revealed: false,
  linked_at: '2026-11-17T10:00:00Z',
  is_owner: true,
};

function open(current: () => unknown, links: () => unknown[] = () => [], extra: Route[] = []) {
  const script = scripted([
    ...extra,
    ...baseRoutes(),
    { method: 'GET', path: DETAIL, respond: () => ok(current()) },
    { method: 'GET', path: NPCS, respond: () => ok(links()) },
    { method: 'GET', path: `${DETAIL}/sheets`, respond: () => ok([]) },
    { method: 'GET', path: '/sheets/owned', respond: () => ok([]) },
    { method: 'GET', path: `${DETAIL}/chat/messages`, respond: () => ok({ messages: [] }) },
  ]);
  renderApp(DETAIL, { client: clientFor(script.transport) });
  return script;
}

const inviteHeading = () => ({ name: message('invite.heading'), level: 2 });
const npcHeading = () => ({ name: message('campaign.firstNpcHeading') });
const newNpc = () => ({ name: message('campaign.newNpc') });
const partyHeading = () => ({ name: new RegExp(`^${message('campaign.partyHeading')}`) });
const hiddenHeading = () => ({ name: new RegExp(`^${message('campaign.hiddenHeading')}`) });
const inviteButton = () => ({ name: message('invite.heading') });

async function card(heading: { name: string }) {
  const title = await screen.findByRole('heading', heading);
  return title.closest('section') as HTMLElement;
}

describe('campaign screen: empty and half-filled (LGN-760)', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    focusManager.setFocused(undefined);
  });

  it.each([
    ['Edge: an owner alone has no players', true, [OWNER], true],
    ['Edge: another game master counts as company', true, [OWNER, OTHER_GM], false],
    ['Happy path: a player counts as company', true, [OWNER, PLAYER], false],
    ['Edge: a viewer who is not the owner is never alone', false, [OWNER], false],
    ['Edge: an empty member list is not the owner alone', true, [], false],
  ])('%s', (_case, viewerOwner, members, expected) => {
    expect(hasNoPlayers({ viewerOwner, members: members as never })).toBe(expected);
  });

  it('Edge: an empty campaign shows the two first steps and nothing else', async () => {
    open(() => view([OWNER]));

    const invite = await card(inviteHeading());
    const npc = await card(npcHeading());

    expect(within(invite).getByLabelText(message('invite.linkLabel'))).toHaveValue(
      inviteLink(window.location.origin, CODE),
    );
    expect(within(invite).getByText(CODE)).toBeInTheDocument();
    expect(within(npc).getByRole('button', newNpc())).toHaveClass('lg-button--outline');
    expect(invite.parentElement).toBe(npc.parentElement);
    expect(screen.queryByRole('heading', partyHeading())).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', hiddenHeading())).not.toBeInTheDocument();
    expect(screen.queryByRole('button', inviteButton())).not.toBeInTheDocument();
    expect(screen.queryByText('mara')).not.toBeInTheDocument();
  });

  it('Edge: with no invite code the card says so and offers no copy', async () => {
    open(() => view([OWNER], { invite_code: undefined }));

    const invite = await card(inviteHeading());

    expect(within(invite).getByText(message('invite.none'))).toBeInTheDocument();
    expect(within(invite).queryByRole('button')).not.toBeInTheDocument();
  });

  it('Edge: NPCs and no players keep the board under the invite card', async () => {
    open(
      () => view([OWNER]),
      () => [GOBLIN],
    );

    expect(await screen.findByText('Goblin')).toBeInTheDocument();
    expect(await card(inviteHeading())).toBeInTheDocument();
    expect(screen.queryByRole('heading', npcHeading())).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', partyHeading())).not.toBeInTheDocument();
    expect(screen.queryByRole('button', inviteButton())).not.toBeInTheDocument();
  });

  it.each([
    ['Edge: players and no NPCs', [OWNER, PLAYER], {}],
    ['Edge: another game master and no players', [OWNER, OTHER_GM], {}],
    [
      'Edge: a game master who is not the owner',
      [OWNER, OTHER_GM],
      { viewer_owner: false, viewer_user_id: GM_ID },
    ],
  ])('%s keep the party and replace the board', async (_case, members, overrides) => {
    open(() => view(members, overrides));

    const npc = await card(npcHeading());

    expect(within(npc).getByRole('button', newNpc())).toHaveClass('lg-button--primary');
    expect(screen.getByRole('heading', partyHeading())).toBeInTheDocument();
    expect(screen.getByRole('button', inviteButton())).toBeInTheDocument();
    expect(screen.queryByRole('heading', inviteHeading())).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', hiddenHeading())).not.toBeInTheDocument();
  });

  it('Error: an NPC list that fails to load keeps the board and its error', async () => {
    open(
      () => view([OWNER, PLAYER]),
      () => [],
      [{ method: 'GET', path: NPCS, respond: () => fail('INTERNAL', 500) }],
    );

    expect(await screen.findByRole('heading', hiddenHeading())).toBeInTheDocument();
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.queryByRole('heading', npcHeading())).not.toBeInTheDocument();
  });

  it('Edge: nothing is offered while the NPC list is loading', async () => {
    open(
      () => view([OWNER, PLAYER]),
      () => [],
      [{ method: 'GET', path: NPCS, respond: () => new Promise(() => {}) }],
    );

    expect(await screen.findByRole('heading', hiddenHeading())).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /^New NPC/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', npcHeading())).not.toBeInTheDocument();
  });

  it('Edge: a campaign being deleted does not offer the first NPC', async () => {
    open(() => view([OWNER], { status: 'deleting' }));

    const npc = await card(npcHeading());

    expect(within(npc).getByRole('button', newNpc())).toBeDisabled();
  });

  it.each([
    ['Happy path: the card copies the invite link', true, 'invite.copied' as const],
    ['Error: a refused clipboard is reported on the card', false, 'invite.copyFailed' as const],
  ])('%s', async (_case, allowed, outcome) => {
    const user = userEvent.setup();
    const write = vi
      .spyOn(navigator.clipboard, 'writeText')
      .mockImplementation(() =>
        allowed ? Promise.resolve() : Promise.reject(new Error('denied')),
      );
    open(() => view([OWNER]));
    const invite = await card(inviteHeading());

    await user.click(within(invite).getByRole('button', { name: message('invite.copyLink') }));

    expect(write).toHaveBeenCalledWith(inviteLink(window.location.origin, CODE));
    expect(await within(invite).findByText(message(outcome))).toBeInTheDocument();
  });

  it.each([
    ['Happy path: settings make a new invite code and the card follows', true],
    ['Error: a refused rotation keeps the code and says why', false],
  ])('%s', async (_case, accepted) => {
    const user = userEvent.setup();
    let code = CODE;
    open(
      () => view([OWNER], { invite_code: code }),
      () => [],
      [
        {
          method: 'POST',
          path: `${DETAIL}/invite/rotate`,
          respond: () => {
            if (!accepted) return fail('FORBIDDEN', 403);
            code = NEXT_CODE;
            return ok(view([OWNER], { invite_code: code }));
          },
        },
      ],
    );
    const invite = await card(inviteHeading());
    await user.click(screen.getByRole('button', { name: message('campaign.settingsHeading') }));
    const settings = await card({ name: message('campaign.settingsHeading') });

    await user.click(within(settings).getByRole('button', { name: message('invite.rotate') }));
    const dialog = await screen.findByRole('dialog', { name: message('invite.rotateTitle') });
    await user.click(within(dialog).getByRole('button', { name: message('invite.rotateConfirm') }));

    if (accepted) {
      expect(await within(invite).findByText(NEXT_CODE)).toBeInTheDocument();
      expect(within(invite).queryByText(CODE)).not.toBeInTheDocument();
    } else {
      expect(await within(settings).findByRole('alert')).toBeInTheDocument();
      expect(within(invite).getByText(CODE)).toBeInTheDocument();
    }
  });

  it('Edge: removing the last player moves focus to the invite card', async () => {
    const user = userEvent.setup();
    let members: unknown[] = [OWNER, PLAYER];
    open(
      () => view(members),
      () => [],
      [
        {
          method: 'POST',
          path: `${DETAIL}/members/${PLAYER_ID}/remove`,
          respond: () => {
            members = [OWNER];
            return ok(view(members));
          },
        },
      ],
    );

    await user.click(
      await screen.findByRole('button', {
        name: messageWith('sheets.moreFor', { name: 'tomas' }),
      }),
    );
    await user.click(screen.getByRole('menuitem', { name: message('campaign.remove') }));
    await user.click(screen.getByRole('button', { name: message('campaign.removeConfirm') }));

    const heading = await screen.findByRole('heading', inviteHeading());
    await waitFor(() => expect(heading).toHaveFocus());
  });

  it('Edge: unlinking the last NPC moves focus to the first-step card', async () => {
    const user = userEvent.setup();
    let links: unknown[] = [GOBLIN];
    open(
      () => view([OWNER, PLAYER]),
      () => links,
      [
        {
          method: 'DELETE',
          path: `${NPCS}/${OTHER_SHEET_ID}`,
          respond: () => {
            links = [];
            return { status: 204, body: '' };
          },
        },
      ],
    );

    await user.click(
      await screen.findByRole('button', {
        name: messageWith('sheets.moreFor', { name: 'Goblin' }),
      }),
    );
    await user.click(screen.getByRole('menuitem', { name: message('campaign.unlinkAction') }));

    const heading = await screen.findByRole('heading', npcHeading());
    await waitFor(() => expect(heading).toHaveFocus());
  });

  const refocus = () => {
    focusManager.setFocused(false);
    focusManager.setFocused(true);
  };

  it('Error: a refresh that fails over an empty list shows the error, not the card', async () => {
    let failing = false;
    open(
      () => view([OWNER, PLAYER]),
      () => [],
      [{ method: 'GET', path: NPCS, respond: () => (failing ? fail('INTERNAL', 500) : ok([])) }],
    );
    await card(npcHeading());

    failing = true;
    refocus();

    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.getByRole('heading', hiddenHeading())).toBeInTheDocument();
    expect(screen.queryByRole('heading', npcHeading())).not.toBeInTheDocument();
  });

  it('Happy path: linking the first NPC moves focus to the board', async () => {
    const user = userEvent.setup();
    let links: unknown[] = [];
    open(
      () => view([OWNER, PLAYER]),
      () => links,
      [
        {
          method: 'GET',
          path: '/sheets/owned',
          respond: () =>
            ok([
              {
                id: OTHER_SHEET_ID,
                name: 'Goblin',
                template_id: TEMPLATE_ID,
                kind: 'npc',
                data: {},
                created_at: '2026-11-17T10:00:00Z',
                updated_at: '2026-11-17T10:00:00Z',
              },
            ]),
        },
        {
          method: 'PUT',
          path: NPCS,
          respond: () => {
            links = [GOBLIN];
            return ok(GOBLIN);
          },
        },
      ],
    );
    const npc = await card(npcHeading());

    await user.click(within(npc).getByRole('button', newNpc()));
    await user.click(await screen.findByRole('button', { name: message('campaign.npcLink') }));

    const heading = await screen.findByRole('heading', hiddenHeading());
    await waitFor(() => expect(heading.parentElement).toHaveFocus());
  });

  it('Edge: a cancelled dialog leaves focus alone when an NPC arrives later', async () => {
    const user = userEvent.setup();
    let links: unknown[] = [];
    open(
      () => view([OWNER, PLAYER]),
      () => links,
    );
    const npc = await card(npcHeading());

    await user.click(within(npc).getByRole('button', newNpc()));
    await screen.findByRole('dialog');
    await user.keyboard('{Escape}');
    (document.activeElement as HTMLElement).blur();
    links = [GOBLIN];
    refocus();

    await screen.findByRole('heading', hiddenHeading());
    expect(document.body).toHaveFocus();
  });

  it('Edge: a panel left open stays closed when a player joins after the party emptied', async () => {
    const user = userEvent.setup();
    let members: unknown[] = [OWNER, PLAYER];
    open(() => view(members));
    await user.click(await screen.findByRole('button', inviteButton()));

    members = [OWNER];
    refocus();
    await card(npcHeading());
    await waitFor(() =>
      expect(screen.queryByRole('button', inviteButton())).not.toBeInTheDocument(),
    );

    members = [OWNER, PLAYER];
    refocus();

    expect(await screen.findByRole('button', inviteButton())).toHaveAttribute(
      'aria-expanded',
      'false',
    );
    expect(screen.queryByRole('heading', inviteHeading())).not.toBeInTheDocument();
  });
});
