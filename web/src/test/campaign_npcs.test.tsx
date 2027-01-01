import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { HttpRequest } from '../api/transport';
import { message, messageWith } from '../l10n/strings';
import {
  CAMPAIGN_ID,
  MEMBER_ID,
  OTHER_SHEET_ID,
  SHEET_ID,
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
const UNLINK = `${NPCS}/${SHEET_ID}`;
const REVEAL = `${UNLINK}/reveal`;

function ownedSheet(overrides: Record<string, unknown> = {}) {
  return {
    id: SHEET_ID,
    name: 'Goblin',
    template_id: 'fantasy_v1',
    kind: 'npc',
    data: {},
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
    ...overrides,
  };
}

function npcLink(overrides: Record<string, unknown> = {}) {
  return {
    id: '0190c5a0-0000-7000-8000-00000000c009',
    sheet_id: SHEET_ID,
    name: 'Goblin',
    kind: 'npc',
    owner_id: MEMBER_ID,
    owner_name: 'mara',
    revealed: false,
    linked_at: '2026-11-17T10:00:00Z',
    is_owner: true,
    ...overrides,
  };
}

interface World {
  readonly links: () => unknown[];
  readonly link?: Route['respond'];
  readonly unlink?: Route['respond'];
  readonly reveal?: Route['respond'];
  readonly hide?: Route['respond'];
  readonly ownedNpcs?: unknown[];
  readonly ownedEnemies?: unknown[];
}

function npcRoutes(world: World, view = campaignView()): Route[] {
  return [
    ...baseRoutes(),
    { method: 'GET', path: DETAIL, respond: () => ok(view) },
    { method: 'GET', path: `${DETAIL}/sheets`, respond: () => ok([]) },
    {
      method: 'GET',
      path: '/sheets/owned',
      respond: (request: HttpRequest) =>
        ok(
          new URL(request.url).searchParams.get('kind') === 'enemy'
            ? (world.ownedEnemies ?? [])
            : (world.ownedNpcs ?? [ownedSheet()]),
        ),
    },
    { method: 'GET', path: NPCS, respond: () => ok(world.links()) },
    ...(world.link === undefined ? [] : [{ method: 'PUT', path: NPCS, respond: world.link }]),
    {
      method: 'DELETE',
      path: UNLINK,
      respond: world.unlink ?? (() => ({ status: 204, body: '' })),
    },
    ...(world.reveal === undefined ? [] : [{ method: 'PUT', path: REVEAL, respond: world.reveal }]),
    ...(world.hide === undefined ? [] : [{ method: 'DELETE', path: REVEAL, respond: world.hide }]),
  ];
}

const here = path.dirname(fileURLToPath(import.meta.url));
const campaignCss = readFileSync(path.resolve(here, '../campaign/campaign.css'), 'utf8');

function openNpc(name: string) {
  return { name: messageWith('campaign.openNpc', { name }) };
}

function revealToggle(name: string) {
  return { name: messageWith('campaign.revealNpcAccessible', { name }) };
}

function hideToggle(name: string) {
  return { name: messageWith('campaign.hideNpcAccessible', { name }) };
}

function newNpc() {
  return {
    name: new RegExp(`^${message('campaign.newNpc')}( ${message('campaign.newNpcHint')})?$`),
  };
}

async function openNewNpc(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole('button', newNpc()));
  return screen.findByRole('dialog', { name: message('campaign.newNpc') });
}

function moreFor(name: string) {
  return { name: messageWith('sheets.moreFor', { name }) };
}

async function unlink(user: ReturnType<typeof userEvent.setup>, name: string) {
  await user.click(screen.getByRole('button', moreFor(name)));
  await user.click(screen.getByRole('menuitem', { name: message('campaign.unlinkAction') }));
}

function setVisibility(state: 'visible' | 'hidden') {
  Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => state });
  document.dispatchEvent(new Event('visibilitychange', { bubbles: true }));
}

describe('campaign screen: NPC and Enemy links (LGN-219)', () => {
  afterEach(() => {
    vi.useRealTimers();
    setVisibility('visible');
  });
  it('Happy path: a GM links an owned NPC, sees it hidden, and unlinks it', async () => {
    let links: unknown[] = [];
    const script = scripted(
      npcRoutes({
        links: () => links,
        link: () => {
          links = [npcLink()];
          return ok(npcLink());
        },
        unlink: () => {
          links = [];
          return { status: 204, body: '' };
        },
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });
    await openNewNpc(user);

    expect(await screen.findByLabelText(message('campaign.npcLinkLabel'))).toHaveValue(SHEET_ID);
    await user.click(screen.getByRole('button', { name: message('campaign.npcLink') }));

    expect(await screen.findByText(message('campaign.npcLinked'))).toBeInTheDocument();
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    const row = (await screen.findByRole('link', openNpc('Goblin'))).closest('li');
    expect(row).not.toBeNull();
    expect(within(row as HTMLElement).getByRole('button', revealToggle('Goblin'))).toHaveAttribute(
      'aria-pressed',
      'false',
    );
    expect(within(row as HTMLElement).getByRole('button', revealToggle('Goblin'))).toHaveClass(
      'lg-button',
      'lg-button--primary',
    );
    expect(within(row as HTMLElement).getByText(message('kind.npc'))).toBeInTheDocument();
    expect(JSON.parse(script.calls('PUT', NPCS)[0]?.request.body ?? '')).toEqual({
      sheet_id: SHEET_ID,
    });

    await unlink(user, 'Goblin');

    await waitFor(() =>
      expect(screen.queryByRole('link', openNpc('Goblin'))).not.toBeInTheDocument(),
    );
    expect(script.calls('DELETE', UNLINK)).toHaveLength(1);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('Edge: a sheet already linked to this Campaign is not offered again', async () => {
    const other = ownedSheet({ id: OTHER_SHEET_ID, name: 'Hobgoblin' });
    const script = scripted(
      npcRoutes({
        links: () => [npcLink()],
        ownedNpcs: [ownedSheet(), other],
      }),
    );
    renderApp(DETAIL, { client: clientFor(script.transport) });
    const user = userEvent.setup();
    await openNewNpc(user);

    const select = await screen.findByLabelText(message('campaign.npcLinkLabel'));
    expect(within(select).queryByRole('option', { name: 'Goblin' })).not.toBeInTheDocument();
    expect(within(select).getByRole('option', { name: 'Hobgoblin' })).toBeInTheDocument();
  });

  it('Edge: when every owned sheet is already linked there is nothing to link', async () => {
    const script = scripted(
      npcRoutes({
        links: () => [npcLink()],
        ownedNpcs: [ownedSheet()],
      }),
    );
    renderApp(DETAIL, { client: clientFor(script.transport) });
    const user = userEvent.setup();
    await openNewNpc(user);

    expect(await screen.findByText(message('campaign.noEligibleNpcs'))).toBeInTheDocument();
    expect(
      screen.queryByRole('combobox', { name: message('campaign.npcLinkLabel') }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: a link that already exists and is revealed says it is visible', async () => {
    const script = scripted(
      npcRoutes({
        links: () => [npcLink()],
        ownedNpcs: [ownedSheet(), ownedSheet({ id: OTHER_SHEET_ID, name: 'Hobgoblin' })],
        link: () => ok(npcLink({ revealed: true })),
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });
    await openNewNpc(user);

    await screen.findByLabelText(message('campaign.npcLinkLabel'));
    await user.click(screen.getByRole('button', { name: message('campaign.npcLink') }));

    expect(await screen.findByText(message('campaign.npcLinkedRevealed'))).toBeInTheDocument();
    expect(screen.queryByText(message('campaign.npcLinked'))).not.toBeInTheDocument();
  });

  it('Edge: a link that starts hidden says so', async () => {
    const script = scripted(
      npcRoutes({
        links: () => [],
        ownedNpcs: [ownedSheet()],
        link: () => ok(npcLink({ revealed: false })),
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });
    await openNewNpc(user);

    await screen.findByLabelText(message('campaign.npcLinkLabel'));
    await user.click(screen.getByRole('button', { name: message('campaign.npcLink') }));

    expect(await screen.findByText(message('campaign.npcLinked'))).toBeInTheDocument();
    expect(screen.queryByText(message('campaign.npcLinkedRevealed'))).not.toBeInTheDocument();
  });

  it('Error: a link refused because the user is no longer a GM shows the forbidden copy', async () => {
    const script = scripted(
      npcRoutes({
        links: () => [],
        link: () => fail('CAMPAIGN_FORBIDDEN', 403),
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });
    await openNewNpc(user);

    await screen.findByLabelText(message('campaign.npcLinkLabel'));
    await user.click(screen.getByRole('button', { name: message('campaign.npcLink') }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      message('api.error.campaignForbidden'),
    );
    expect(screen.getByLabelText(message('campaign.npcLinkLabel'))).toHaveValue(SHEET_ID);
  });

  it('Edge: unlinking an already unlinked sheet is handled gracefully and refreshes the list', async () => {
    let links: unknown[] = [npcLink()];
    const script = scripted(
      npcRoutes({
        links: () => links,
        unlink: () => {
          links = [];
          return fail('NOT_FOUND', 404);
        },
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });

    await screen.findByRole('link', openNpc('Goblin'));
    await unlink(user, 'Goblin');

    await waitFor(() =>
      expect(screen.queryByRole('link', openNpc('Goblin'))).not.toBeInTheDocument(),
    );
    expect(script.calls('DELETE', UNLINK)).toHaveLength(1);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('Happy path: any GM reveals and hides the sheet through one toggle, refreshing the list', async () => {
    let links = [npcLink({ revealed: false, is_owner: false, owner_name: 'tomas' })];
    const script = scripted(
      npcRoutes({
        links: () => links,
        reveal: () => {
          links = [npcLink({ revealed: true, is_owner: false, owner_name: 'tomas' })];
          return ok(links[0]);
        },
        hide: () => {
          links = [npcLink({ revealed: false, is_owner: false, owner_name: 'tomas' })];
          return ok(links[0]);
        },
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });

    const toggle = await screen.findByRole('button', revealToggle('Goblin'));
    expect(toggle).toHaveAttribute('aria-pressed', 'false');
    expect(toggle).toHaveTextContent(message('campaign.revealShort'));
    expect(screen.queryByRole('button', moreFor('Goblin'))).not.toBeInTheDocument();

    await user.click(toggle);

    await waitFor(() => expect(script.calls('PUT', REVEAL)).toHaveLength(1));
    await waitFor(() =>
      expect(screen.getByRole('button', hideToggle('Goblin'))).toHaveAttribute(
        'aria-pressed',
        'true',
      ),
    );
    expect(screen.getByText(message('campaign.npcRevealedNotice'))).toBeInTheDocument();
    expect(screen.getByRole('button', hideToggle('Goblin'))).toHaveTextContent(
      message('campaign.hideShort'),
    );
    await waitFor(() => expect(script.calls('GET', NPCS).length).toBeGreaterThanOrEqual(2));

    await user.click(screen.getByRole('button', hideToggle('Goblin')));

    await waitFor(() => expect(script.calls('DELETE', REVEAL)).toHaveLength(1));
    await waitFor(() =>
      expect(screen.getByRole('button', revealToggle('Goblin'))).toHaveAttribute(
        'aria-pressed',
        'false',
      ),
    );
    expect(screen.getByText(message('campaign.npcHiddenNotice'))).toBeInTheDocument();
  });

  it('Happy path: the reveal and hide buttons name the visible action and the NPC', async () => {
    let links = [npcLink({ revealed: false, is_owner: true })];
    const script = scripted(
      npcRoutes({
        links: () => links,
        reveal: () => {
          links = [npcLink({ revealed: true, is_owner: true })];
          return ok(links[0]);
        },
        hide: () => {
          links = [npcLink({ revealed: false, is_owner: true })];
          return ok(links[0]);
        },
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });

    const reveal = await screen.findByRole('button', revealToggle('Goblin'));
    const revealVisible = message('campaign.revealShort');
    expect(reveal).toHaveTextContent(revealVisible);
    expect(reveal).toHaveAccessibleName(
      messageWith('campaign.revealNpcAccessible', { name: 'Goblin' }),
    );
    expect(reveal).toHaveAccessibleName(new RegExp(`^${revealVisible}`));

    await user.click(reveal);

    const hide = await screen.findByRole('button', hideToggle('Goblin'));
    const hideVisible = message('campaign.hideShort');
    expect(hide).toHaveTextContent(hideVisible);
    expect(hide).toHaveAccessibleName(
      messageWith('campaign.hideNpcAccessible', { name: 'Goblin' }),
    );
    expect(hide).toHaveAccessibleName(new RegExp(`^${hideVisible}`));
    expect(hideVisible).not.toBe(revealVisible);
  });

  it('Error: a refused reveal shows the forbidden copy and leaves the link hidden', async () => {
    const script = scripted(
      npcRoutes({
        links: () => [npcLink({ revealed: false })],
        reveal: () => fail('CAMPAIGN_FORBIDDEN', 403),
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });

    await user.click(await screen.findByRole('button', revealToggle('Goblin')));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      message('api.error.campaignForbidden'),
    );
    expect(screen.getByRole('button', revealToggle('Goblin'))).toHaveAttribute(
      'aria-pressed',
      'false',
    );
  });

  it('Error: revealing a link that is gone shows the not-found copy and drops it from the list', async () => {
    let links = [npcLink({ revealed: false })];
    const script = scripted(
      npcRoutes({
        links: () => links,
        reveal: () => {
          links = [];
          return fail('NOT_FOUND', 404);
        },
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });

    await user.click(await screen.findByRole('button', revealToggle('Goblin')));

    expect(await screen.findByRole('alert')).toHaveTextContent(message('api.error.notFound'));
    await waitFor(() =>
      expect(screen.queryByRole('link', openNpc('Goblin'))).not.toBeInTheDocument(),
    );
  });

  it('Edge: a player sees only the revealed NPCs and never a reveal or unlink control', async () => {
    const script = scripted(
      npcRoutes(
        { links: () => [npcLink({ revealed: true, is_owner: false })] },
        campaignView({ viewer_role: 'player', viewer_owner: false }),
      ),
    );
    renderApp(DETAIL, { client: clientFor(script.transport) });

    expect(await screen.findByText('Goblin', { selector: 'span.lg-campaign__name' })).toHaveClass(
      'lg-campaign__name--revealed',
    );
    const row = (await screen.findByText('Goblin', { selector: 'span.lg-campaign__name' })).closest(
      'li',
    );
    expect(row).not.toBeNull();
    expect((row as HTMLElement).textContent?.trim()).toBe('Goblin');
    expect(screen.queryByRole('link', openNpc('Goblin'))).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', {
        name: messageWith('campaign.revealNpcAccessible', { name: 'Goblin' }),
      }),
    ).not.toBeInTheDocument();
    expect(screen.queryByRole('button', moreFor('Goblin'))).not.toBeInTheDocument();
    expect(screen.queryByRole('button', newNpc())).not.toBeInTheDocument();
    expect(script.calls('GET', NPCS)).toHaveLength(1);
  });

  it('Edge: a revealed name carries the success dot that marks it as visible', () => {
    expect(campaignCss).toMatch(
      /\.lg-campaign__name--revealed::before\s*\{[^}]*background-color:\s*var\(--lg-color-success\)/,
    );
  });

  it('Edge: a player with nothing revealed sees the player empty state', async () => {
    const script = scripted(
      npcRoutes({ links: () => [] }, campaignView({ viewer_role: 'player', viewer_owner: false })),
    );
    renderApp(DETAIL, { client: clientFor(script.transport) });

    expect(await screen.findByText(message('campaign.playerNpcsEmpty'))).toBeInTheDocument();
  });

  it('Happy path: the NPC list polls while the tab is visible and pauses while hidden', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const script = scripted(
      npcRoutes(
        { links: () => [npcLink({ revealed: true })] },
        campaignView({ viewer_role: 'player', viewer_owner: false }),
      ),
    );
    renderApp(DETAIL, { client: clientFor(script.transport) });

    await screen.findByText('Goblin', { selector: 'span.lg-campaign__name' });
    expect(script.calls('GET', NPCS)).toHaveLength(1);

    await act(async () => {
      vi.advanceTimersByTime(60_000);
    });
    await waitFor(() => expect(script.calls('GET', NPCS)).toHaveLength(2));

    setVisibility('hidden');
    await act(async () => {
      vi.advanceTimersByTime(180_000);
    });
    expect(script.calls('GET', NPCS)).toHaveLength(2);

    setVisibility('visible');
    await waitFor(() => expect(script.calls('GET', NPCS)).toHaveLength(3));
  });

  it.each([
    ['no owned NPC or Enemy sheet', [], []],
    ['owned sheets of another Template', [{ ...ownedSheet(), template_id: 'other_v1' }], []],
  ])('Edge: %s leaves nothing to link and says why', async (_label, ownedNpcs, ownedEnemies) => {
    const script = scripted(npcRoutes({ links: () => [], ownedNpcs, ownedEnemies }));
    renderApp(DETAIL, { client: clientFor(script.transport) });
    const user = userEvent.setup();
    await openNewNpc(user);

    expect(await screen.findByText(message('campaign.noEligibleNpcs'))).toBeInTheDocument();
    expect(
      screen.queryByRole('combobox', { name: message('campaign.npcLinkLabel') }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: message('campaign.npcLink') }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: an Enemy sheet is offered beside an NPC and linked with its kind', async () => {
    let links: unknown[] = [];
    const enemy = ownedSheet({
      id: '0190c5a0-0000-7000-8000-00000000c00a',
      name: 'Owlbear',
      kind: 'enemy',
    });
    const script = scripted(
      npcRoutes({
        links: () => links,
        ownedNpcs: [],
        ownedEnemies: [enemy],
        link: () => {
          links = [npcLink({ sheet_id: enemy.id, name: 'Owlbear', kind: 'enemy' })];
          return ok(links[0]);
        },
      }),
    );
    const user = userEvent.setup();
    renderApp(DETAIL, { client: clientFor(script.transport) });
    await openNewNpc(user);

    const select = await screen.findByLabelText(message('campaign.npcLinkLabel'));
    expect(within(select).getByRole('option', { name: 'Owlbear' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: message('campaign.npcLink') }));

    expect(await screen.findByRole('link', openNpc('Owlbear'))).toBeInTheDocument();
  });
});
