import { describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import {
  CAMPAIGN_ID,
  MEMBER_ID,
  PLAYER_ID,
  SHEET_ID,
  OTHER_SHEET_ID,
  baseRoutes,
  campaignView,
  clientFor,
  fail,
  ok,
  scripted,
} from './campaign_helpers';
import type { Route } from './campaign_helpers';
import { renderApp } from './render';
import { TEMPLATE_ID, sheetPayload, templateDetailPayload } from './sheet_fixtures';

const NPC_ID = '0190c5a0-0000-7000-8000-00000000c010';
const DETAIL = `/campaigns/${CAMPAIGN_ID}`;
const SHEETS = `${DETAIL}/sheets`;
const NPCS = `${DETAIL}/npcs`;
const TIMESTAMP = '2026-12-01T00:00:00Z';

function playerSheet(id: string, name: string) {
  return { id, name, template_id: TEMPLATE_ID, owner_id: PLAYER_ID, updated_at: TIMESTAMP };
}

function npcLink(sheetId: string, name: string) {
  return {
    id: `link-${sheetId}`,
    sheet_id: sheetId,
    name,
    kind: 'npc',
    owner_id: MEMBER_ID,
    owner_name: 'mara',
    revealed: false,
    linked_at: TIMESTAMP,
    is_owner: true,
  };
}

interface Fixture {
  readonly role?: 'gm' | 'player';
  readonly players?: unknown[];
  readonly npcs?: unknown[];
  readonly campaignFails?: boolean;
  readonly unlinkNpcOnRead?: boolean;
  readonly currentPath?: string;
}

function routesFor(fixture: Fixture): Route[] {
  let unlinked = false;
  const role = fixture.role ?? 'gm';
  const campaign: Route = {
    method: 'GET',
    path: DETAIL,
    respond: () =>
      fixture.campaignFails === true
        ? fail('INTERNAL', 500)
        : ok(campaignView({ viewer_role: role, viewer_owner: role === 'gm' })),
  };
  return [
    ...baseRoutes(),
    campaign,
    { method: 'GET', path: SHEETS, respond: () => ok(fixture.players ?? []) },
    { method: 'GET', path: NPCS, respond: () => ok(unlinked ? [] : (fixture.npcs ?? [])) },
    {
      method: 'GET',
      path: `${SHEETS}/${SHEET_ID}`,
      respond: () => ok(sheetPayload({ name: 'Aragorn' })),
    },
    {
      method: 'GET',
      path: `${SHEETS}/${OTHER_SHEET_ID}`,
      respond: () => ok(sheetPayload({ id: OTHER_SHEET_ID, name: 'Brenna' })),
    },
    {
      method: 'GET',
      path: `${NPCS}/${NPC_ID}`,
      respond: () => {
        if (fixture.unlinkNpcOnRead === true) {
          unlinked = true;
          return fail('NOT_FOUND', 404);
        }
        return ok(sheetPayload({ id: NPC_ID, name: 'Goblin' }));
      },
    },
    {
      method: 'GET',
      path: `/templates/${TEMPLATE_ID}`,
      respond: () => ok(templateDetailPayload()),
    },
  ];
}

function mount(fixture: Fixture) {
  const script = scripted(routesFor(fixture));
  renderApp(fixture.currentPath ?? `${SHEETS}/${SHEET_ID}`, {
    client: clientFor(script.transport),
  });
  return script;
}

function chevron() {
  return screen.queryByRole('button', { name: message('trail.switchSheet') });
}

async function openSwitcher(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole('button', { name: message('trail.switchSheet') }));
  return screen.findByRole('listbox', { name: message('trail.listCampaignSheets') });
}

describe('Campaign sheet switcher (LGN-687)', () => {
  it('Happy path: the GM sees Players and NPCs groups and choosing an NPC opens its read-only route', async () => {
    const user = userEvent.setup();
    const script = mount({
      players: [playerSheet(SHEET_ID, 'Aragorn'), playerSheet(OTHER_SHEET_ID, 'Brenna')],
      npcs: [npcLink(NPC_ID, 'Goblin')],
    });

    const list = await openSwitcher(user);
    expect(
      within(list).getByRole('group', { name: message('campaign.playersHeading') }),
    ).toBeVisible();
    expect(
      within(list).getByRole('group', { name: message('campaign.npcsHeading') }),
    ).toBeVisible();
    expect(within(list).getByRole('option', { name: /Brenna/ })).toHaveTextContent('tomas');
    expect(within(list).getByRole('option', { name: /Goblin/ })).toBeVisible();

    await user.click(within(list).getByRole('option', { name: /Goblin/ }));

    expect(await screen.findByRole('heading', { name: 'Goblin', level: 1 })).toBeInTheDocument();
    expect(script.calls('GET', `${NPCS}/${NPC_ID}`).length).toBeGreaterThan(0);
  });

  it('Edge: an empty group is not shown, and a list with only Players shows only Players', async () => {
    const user = userEvent.setup();
    mount({ players: [playerSheet(SHEET_ID, 'Aragorn'), playerSheet(OTHER_SHEET_ID, 'Brenna')] });

    const list = await openSwitcher(user);
    expect(
      within(list).getByRole('group', { name: message('campaign.playersHeading') }),
    ).toBeVisible();
    expect(screen.queryByText(message('campaign.npcsHeading'))).not.toBeInTheDocument();
  });

  it('Edge: a list with only NPCs shows only the NPC group', async () => {
    const user = userEvent.setup();
    mount({ npcs: [npcLink(NPC_ID, 'Goblin')] });

    const list = await openSwitcher(user);
    expect(
      within(list).getByRole('group', { name: message('campaign.npcsHeading') }),
    ).toBeVisible();
    expect(screen.queryByText(message('campaign.playersHeading'))).not.toBeInTheDocument();
  });

  it('Edge: the chevron still shows when the current sheet is missing from the lists but others exist', async () => {
    const user = userEvent.setup();
    mount({ players: [playerSheet(OTHER_SHEET_ID, 'Brenna')] });

    const list = await openSwitcher(user);
    expect(within(list).getByRole('option', { name: /Brenna/ })).toBeVisible();
    expect(within(list).queryByRole('option', { name: /Aragorn/ })).not.toBeInTheDocument();
  });

  it('Error: a Player on a campaign sheet route sees no chevron and the lists are never requested', async () => {
    const script = mount({
      role: 'player',
      players: [playerSheet(SHEET_ID, 'Aragorn'), playerSheet(OTHER_SHEET_ID, 'Brenna')],
      npcs: [npcLink(NPC_ID, 'Goblin')],
    });

    await screen.findByRole('heading', { name: 'Aragorn', level: 1 });
    expect(chevron()).not.toBeInTheDocument();
    expect(script.calls('GET', SHEETS)).toHaveLength(0);
    expect(script.calls('GET', NPCS)).toHaveLength(0);
  });

  it('Error: while the campaign role is unknown because the campaign failed, there is no chevron', async () => {
    const script = mount({
      campaignFails: true,
      players: [playerSheet(OTHER_SHEET_ID, 'Brenna')],
    });

    await waitFor(() => expect(script.calls('GET', DETAIL).length).toBeGreaterThan(0));
    expect(chevron()).not.toBeInTheDocument();
    expect(script.calls('GET', SHEETS)).toHaveLength(0);
  });

  it('Error: a sheet unlinked while the panel is open shows the unavailable copy, and the trail stays usable', async () => {
    const user = userEvent.setup();
    const script = mount({
      npcs: [npcLink(NPC_ID, 'Goblin')],
      players: [playerSheet(SHEET_ID, 'Aragorn'), playerSheet(OTHER_SHEET_ID, 'Brenna')],
      unlinkNpcOnRead: true,
    });

    await screen.findByRole('heading', { name: 'Aragorn', level: 1 });
    const list = await openSwitcher(user);
    await user.click(within(list).getByRole('option', { name: /Goblin/ }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message('gm.npcUnavailable'));
    expect(chevron()).toBeInTheDocument();
    const again = await openSwitcher(user);
    await waitFor(() =>
      expect(within(again).queryByRole('option', { name: /Goblin/ })).not.toBeInTheDocument(),
    );
    expect(script.calls('GET', NPCS).length).toBeGreaterThan(1);
    await user.click(within(again).getByRole('option', { name: /Brenna/ }));
    expect(await screen.findByRole('heading', { name: 'Brenna', level: 1 })).toBeInTheDocument();
  });
});
