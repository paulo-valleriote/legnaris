import { afterEach, describe, expect, it } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import {
  CAMPAIGN_ID,
  SHEET_ID,
  baseRoutes,
  campaignView,
  clientFor,
  ok,
  scripted,
} from './campaign_helpers';
import { setViewportWidth } from './match_media';
import { renderApp } from './render';

const DETAIL = `/campaigns/${CAMPAIGN_ID}`;

type Viewer = 'owner' | 'gm' | 'player';

function open(viewer: Viewer, overrides: Record<string, unknown> = {}, path = DETAIL) {
  const view = campaignView({
    viewer_role: viewer === 'player' ? 'player' : 'gm',
    viewer_owner: viewer === 'owner',
    ...overrides,
  });
  const script = scripted([
    ...baseRoutes(),
    { method: 'GET', path: DETAIL, respond: () => ok(view) },
    { method: 'GET', path: `${DETAIL}/sheets`, respond: () => ok([]) },
    { method: 'GET', path: `${DETAIL}/npcs`, respond: () => ok([]) },
    { method: 'GET', path: '/sheets/owned', respond: () => ok([]) },
  ]);
  renderApp(path, { client: clientFor(script.transport) });
}

async function header(): Promise<HTMLElement> {
  const scope = await screen.findByTestId('campaign-scope');
  const element = scope.closest('header');
  expect(element).not.toBeNull();
  return element as HTMLElement;
}

function headerButtons(element: HTMLElement): (string | null)[] {
  return within(element)
    .getAllByRole('button')
    .map((button) => button.getAttribute('aria-label'));
}

describe('campaign screen header (LGN-760)', () => {
  it.each<[string, Viewer, string[]]>([
    [
      'Happy path: the owner gets invite and the settings gear, never leave',
      'owner',
      [message('invite.heading'), message('campaign.settingsHeading')],
    ],
    [
      'Edge: a game master who is not the owner gets leave and invite, no gear',
      'gm',
      [message('campaign.leave'), message('invite.heading')],
    ],
    ['Edge: a player gets leave alone', 'player', [message('campaign.leave')]],
  ])('%s', async (_name, viewer, expected) => {
    open(viewer);

    const element = await header();

    expect(headerButtons(element)).toEqual(expected);
    expect(screen.getAllByRole('button', { name: expected[0] })).toHaveLength(1);
  });

  it('Happy path: the gear shows no text and keeps its name as a tooltip', async () => {
    open('owner');

    const gear = within(await header()).getByRole('button', {
      name: message('campaign.settingsHeading'),
    });

    expect(gear).toHaveAttribute('title', message('campaign.settingsHeading'));
    expect(gear).toHaveTextContent('');
  });

  it('Happy path: the gear opens and closes the settings by keyboard alone', async () => {
    const user = userEvent.setup();
    open('owner');
    const gear = within(await header()).getByRole('button', {
      name: message('campaign.settingsHeading'),
    });

    gear.focus();
    await user.keyboard('{Enter}');

    expect(gear).toHaveAttribute('aria-expanded', 'true');
    expect(
      screen.getByRole('heading', { name: message('campaign.settingsHeading') }),
    ).toBeInTheDocument();

    await user.keyboard(' ');

    expect(gear).toHaveAttribute('aria-expanded', 'false');
    expect(
      screen.queryByRole('heading', { name: message('campaign.settingsHeading') }),
    ).not.toBeInTheDocument();
  });

  it('Edge: a campaign being deleted blocks leaving', async () => {
    open('player', { status: 'deleting' });

    const leave = within(await header()).getByRole('button', { name: message('campaign.leave') });

    expect(leave).toBeDisabled();
  });
});

describe('the phone chat entry slot in the navigation bar (LGN-760)', () => {
  afterEach(() => setViewportWidth(1280));

  it('Happy path: a phone campaign screen holds the chat button in the navigation', async () => {
    setViewportWidth(390);
    open('player');

    await header();
    const nav = screen.getByRole('navigation', { name: message('nav.primaryLabel') });

    expect(
      await within(nav).findByRole('button', { name: message('chat.open') }),
    ).toBeInTheDocument();
    expect(document.querySelector('.lg-chat-fab')).toBeNull();
  });

  it.each([
    ['Edge: a tablet keeps the floating button', 1024, DETAIL],
    [
      'Edge: a sheet opened from the campaign keeps the floating button',
      390,
      `${DETAIL}/sheets/${SHEET_ID}`,
    ],
  ])('%s', async (_name, width, path) => {
    setViewportWidth(width);
    open('gm', {}, path);

    expect(await screen.findByRole('button', { name: message('chat.open') })).toHaveClass(
      'lg-chat-fab',
    );
    expect(document.querySelector('[data-sheet-chat]')).toBeNull();
  });
});
