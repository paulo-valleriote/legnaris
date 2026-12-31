import { afterEach, describe, expect, it } from 'vitest';
import { focusManager } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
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
const CHARACTER = `${DETAIL}/character`;
const VIEWER = '0190c5a0-0000-7000-8000-00000000e001';

function member(
  id: number,
  username: string,
  role: 'gm' | 'player',
  characterName = '',
  owner = false,
) {
  return {
    user_id: id === 0 ? VIEWER : `0190c5a0-0000-7000-8000-00000000e00${id + 1}`,
    username,
    role,
    owner,
    joined_at: '2026-11-17T10:00:00Z',
    character_name: characterName,
  };
}

const MEMBERS = [
  member(1, 'mara', 'gm', '', true),
  member(0, 'tomas', 'player', 'Brenna'),
  member(2, 'sena', 'player'),
  member(3, 'ines', 'gm'),
  member(4, 'iris', 'player', 'Corvin'),
];

function view(status: 'active' | 'deleting' = 'active') {
  return campaignView({
    status,
    viewer_role: 'player',
    viewer_owner: false,
    viewer_user_id: VIEWER,
    members: MEMBERS,
  });
}

function sheet(id: string, name: string, campaignId?: string) {
  return {
    id,
    name,
    template_id: TEMPLATE_ID,
    kind: 'character',
    data: {},
    ...(campaignId === undefined ? {} : { campaign_id: campaignId }),
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
  };
}

const LINKED = sheet(SHEET_ID, 'Brenna', CAMPAIGN_ID);
const SPARE = sheet(OTHER_SHEET_ID, 'Rowan');

const TEMPLATE = {
  id: TEMPLATE_ID,
  name: TEMPLATE_NAME,
  default: true,
  kinds: ['character'],
  fields: {},
};

function open(owned: unknown[], extra: Route[] = []) {
  const script = scripted([
    ...extra,
    ...baseRoutes(),
    { method: 'GET', path: DETAIL, respond: () => ok(view()) },
    { method: 'GET', path: `${DETAIL}/npcs`, respond: () => ok([]) },
    { method: 'GET', path: '/sheets/owned', respond: () => ok(owned) },
    { method: 'GET', path: `/templates/${TEMPLATE_ID}`, respond: () => ok(TEMPLATE) },
  ]);
  renderApp(DETAIL, { client: clientFor(script.transport) });
  return script;
}

const openLink = () => ({ name: messageWith('campaign.openCharacter', { name: 'Brenna' }) });
const change = () => ({ name: message('campaign.changeCharacter') });
const create = () => ({
  name: messageWith('campaign.newCharacterFor', { name: TEMPLATE_NAME }),
});

async function openChooser(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole('button', change()));
  return screen.findByRole('dialog', { name: message('campaign.changeCharacter') });
}

describe('campaign screen: player view (LGN-760)', () => {
  afterEach(() => {
    setViewportWidth(1280);
    focusManager.setFocused(undefined);
  });

  it('Happy path: a linked character offers to open it or change it, and nothing else', async () => {
    open([LINKED, SPARE]);

    expect(await screen.findByRole('link', openLink())).toHaveAttribute(
      'href',
      `/sheets/${SHEET_ID}`,
    );
    expect(screen.getByRole('button', change())).toBeInTheDocument();
    expect(screen.queryByLabelText(message('campaign.linkLabel'))).not.toBeInTheDocument();
    expect(screen.queryByRole('button', create())).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: message('campaign.unlink') }),
    ).not.toBeInTheDocument();
  });

  it('Edge: the party lists the others, characters first and game masters last, never the viewer', async () => {
    open([LINKED]);

    const party = await screen.findByRole('list', { name: message('campaign.partyHeading') });
    const rows = within(party)
      .getAllByRole('listitem')
      .map((row) => Array.from(row.children, (cell) => cell.textContent));

    expect(rows).toEqual([
      ['Corvin', 'iris'],
      [message('campaign.partyNoCharacter'), 'sena'],
      ['mara', message('campaigns.owner')],
      ['ines', message('campaigns.roleGm')],
    ]);
    expect(within(party).queryByRole('button')).not.toBeInTheDocument();
  });

  it('Edge: revealed NPCs are names only and cannot be opened', async () => {
    open(
      [LINKED],
      [
        {
          method: 'GET',
          path: `${DETAIL}/npcs`,
          respond: () =>
            ok([
              {
                id: 'n1',
                sheet_id: OTHER_SHEET_ID,
                name: 'Harbor warden',
                kind: 'npc',
                owner_id: VIEWER,
                owner_name: 'mara',
                revealed: true,
                linked_at: '2026-11-17T10:00:00Z',
                is_owner: false,
              },
            ]),
        },
      ],
    );

    const list = await screen.findByRole('list', { name: message('campaign.npcsHeading') });

    expect(within(list).getByRole('listitem')).toHaveTextContent('Harbor warden');
    expect(within(list).queryByRole('link')).not.toBeInTheDocument();
    expect(within(list).queryByRole('button')).not.toBeInTheDocument();
  });

  it('Happy path: without a character the sheet is chosen and linked on the screen', async () => {
    const user = userEvent.setup();
    const script = open([SPARE], [{ method: 'PUT', path: CHARACTER, respond: () => ok(view()) }]);

    const submit = await screen.findByRole('button', { name: message('campaign.link') });
    expect(submit).toBeDisabled();
    expect(await screen.findByRole('button', create())).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText(message('campaign.linkLabel')), OTHER_SHEET_ID);
    await user.click(submit);

    expect(await screen.findByText(message('campaign.linked'))).toBeInTheDocument();
    expect(JSON.parse(script.calls('PUT', CHARACTER)[0]?.request.body ?? '')).toEqual({
      sheet_id: OTHER_SHEET_ID,
    });
  });

  it('Edge: with no eligible sheet the screen says so and still offers a new one', async () => {
    open([]);

    expect(await screen.findByText(message('campaign.noEligibleSheets'))).toBeInTheDocument();
    expect(await screen.findByRole('button', create())).toBeInTheDocument();
    expect(screen.queryByLabelText(message('campaign.linkLabel'))).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: message('campaign.link') }),
    ).not.toBeInTheDocument();
  });

  it('Error: a failed sheet list shows the failure and no character action', async () => {
    open([], [{ method: 'GET', path: '/sheets/owned', respond: () => fail('INTERNAL', 500) }]);

    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.queryByRole('button', change())).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: message('campaign.link') }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: the chooser replaces the character and closes', async () => {
    const user = userEvent.setup();
    const script = open(
      [LINKED, SPARE],
      [{ method: 'PUT', path: CHARACTER, respond: () => ok(view()) }],
    );

    const dialog = await openChooser(user);
    const submit = within(dialog).getByRole('button', { name: message('campaign.replace') });
    expect(submit).toBeDisabled();
    expect(within(dialog).getByText(message('campaign.linkHint'))).toBeInTheDocument();
    await user.selectOptions(
      within(dialog).getByLabelText(message('campaign.linkLabel')),
      OTHER_SHEET_ID,
    );
    await user.click(submit);

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(screen.getByText(message('campaign.linked'))).toBeInTheDocument();
    expect(script.calls('PUT', CHARACTER)).toHaveLength(1);
  });

  it('Edge: with no other sheet the chooser only offers a new one or unlinking', async () => {
    const user = userEvent.setup();
    open([LINKED]);

    const dialog = await openChooser(user);

    expect(within(dialog).getByText(message('campaign.noOtherSheet'))).toBeInTheDocument();
    expect(within(dialog).queryByRole('combobox')).not.toBeInTheDocument();
    expect(await within(dialog).findByRole('button', create())).toBeInTheDocument();
    expect(
      within(dialog).getByRole('button', { name: message('campaign.unlink') }),
    ).toBeInTheDocument();
  });

  it('Happy path: unlinking sends one request without confirmation and closes the chooser', async () => {
    const user = userEvent.setup();
    const script = open(
      [LINKED],
      [{ method: 'DELETE', path: CHARACTER, respond: () => ok(view()) }],
    );

    const dialog = await openChooser(user);
    await user.click(within(dialog).getByRole('button', { name: message('campaign.unlink') }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(screen.getByText(message('campaign.unlinked'))).toBeInTheDocument();
    expect(script.calls('DELETE', CHARACTER)).toHaveLength(1);
  });

  it('Error: a refused action stays in the chooser, and reopening starts clean', async () => {
    const user = userEvent.setup();
    open([LINKED], [{ method: 'DELETE', path: CHARACTER, respond: () => fail('NOT_FOUND', 404) }]);

    const dialog = await openChooser(user);
    await user.click(within(dialog).getByRole('button', { name: message('campaign.unlink') }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      message('api.error.notFound'),
    );
    await user.click(within(dialog).getByRole('button', { name: message('common.close') }));
    expect(within(await openChooser(user)).queryByRole('alert')).not.toBeInTheDocument();
  });

  it('Edge: a new sheet from the chooser swaps it for the create dialog with the warning', async () => {
    const user = userEvent.setup();
    open([LINKED]);

    const chooser = await openChooser(user);
    await user.click(await within(chooser).findByRole('button', create()));

    expect(screen.getAllByRole('dialog')).toHaveLength(1);
    expect(
      screen.queryByRole('dialog', { name: message('campaign.changeCharacter') }),
    ).not.toBeInTheDocument();
  });

  it('Edge: closing the create dialog opened from the chooser returns focus', async () => {
    const user = userEvent.setup();
    open([LINKED]);

    const chooser = await openChooser(user);
    await user.click(await within(chooser).findByRole('button', create()));
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.getByRole('button', change())).toHaveFocus();
  });

  it('Error: a failed refresh after a change is shown while the character is still linked', async () => {
    const user = userEvent.setup();
    let reads = 0;
    open(
      [],
      [
        {
          method: 'GET',
          path: '/sheets/owned',
          respond: () => (reads++ === 0 ? ok([LINKED, SPARE]) : fail('INTERNAL', 500)),
        },
        { method: 'PUT', path: CHARACTER, respond: () => ok(view()) },
      ],
    );

    const dialog = await openChooser(user);
    await user.selectOptions(
      within(dialog).getByLabelText(message('campaign.linkLabel')),
      OTHER_SHEET_ID,
    );
    await user.click(within(dialog).getByRole('button', { name: message('campaign.replace') }));

    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.getByRole('link', openLink())).toBeInTheDocument();
  });

  it('Edge: the character block says it is loading until the sheets arrive', async () => {
    open(
      [],
      [{ method: 'GET', path: '/sheets/owned', respond: () => new Promise<never>(() => {}) }],
    );

    const block = await screen.findByRole('region', { name: message('campaign.linkHeading') });

    expect(within(block).getByText(message('campaign.listLoading'))).toBeInTheDocument();
    expect(within(block).queryByRole('combobox')).not.toBeInTheDocument();
  });

  it('Edge: a character unlinked elsewhere closes the chooser for good', async () => {
    const user = userEvent.setup();
    let reads = 0;
    open(
      [],
      [
        {
          method: 'GET',
          path: '/sheets/owned',
          respond: () => ok(reads++ === 0 ? [LINKED, SPARE] : [SPARE]),
        },
        { method: 'PUT', path: CHARACTER, respond: () => fail('NOT_FOUND', 404) },
      ],
    );

    await openChooser(user);
    focusManager.setFocused(false);
    focusManager.setFocused(true);
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await user.selectOptions(screen.getByLabelText(message('campaign.linkLabel')), OTHER_SHEET_ID);
    await user.click(screen.getByRole('button', { name: message('campaign.link') }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message('api.error.notFound'));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('Edge: after unlinking, focus moves to the block instead of the top of the page', async () => {
    const user = userEvent.setup();
    let reads = 0;
    open(
      [],
      [
        {
          method: 'GET',
          path: '/sheets/owned',
          respond: () => ok(reads++ === 0 ? [LINKED] : [sheet(SHEET_ID, 'Brenna')]),
        },
        { method: 'DELETE', path: CHARACTER, respond: () => ok(view()) },
      ],
    );

    const dialog = await openChooser(user);
    await user.click(within(dialog).getByRole('button', { name: message('campaign.unlink') }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: message('campaign.linkHeading') })).toHaveFocus(),
    );
  });

  it('Edge: a campaign being deleted does not let the character be changed', async () => {
    open([LINKED], [{ method: 'GET', path: DETAIL, respond: () => ok(view('deleting')) }]);

    expect(await screen.findByRole('button', change())).toBeDisabled();
  });

  it.each([
    ['Happy path: one template keeps the short visible label', [TEMPLATE_ID]],
    ['Edge: several templates name each button after its template', [TEMPLATE_ID, 'spare_v1']],
  ])('%s', async (_name, templateIds) => {
    const several = templateIds.length > 1;
    open(
      [],
      [
        {
          method: 'GET',
          path: DETAIL,
          respond: () => ok({ ...view(), template_ids: templateIds }),
        },
        {
          method: 'GET',
          path: '/templates/spare_v1',
          respond: () => ok({ ...TEMPLATE, id: 'spare_v1', name: 'Spare' }),
        },
      ],
    );

    const names = several ? [TEMPLATE_NAME, 'Spare'] : [TEMPLATE_NAME];
    for (const name of names) {
      const accessible = messageWith('campaign.newCharacterFor', { name });
      expect(await screen.findByRole('button', { name: accessible })).toHaveTextContent(
        several ? accessible : message('campaign.newCharacter'),
      );
    }
  });

  it.each([
    ['Happy path: on a phone the chooser rises from the bottom', 390, true],
    ['Edge: on a wide screen the chooser is centred', 1280, false],
  ])('%s', async (_name, width, bottom) => {
    setViewportWidth(width);
    const user = userEvent.setup();
    open([LINKED]);

    const dialog = await openChooser(user);

    expect(dialog.parentElement?.classList.contains('lg-dialog__scrim--bottom')).toBe(bottom);
  });
});
