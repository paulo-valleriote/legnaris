import { describe, expect, it } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import FifthDemoSheet from '../landing/fifth_demo_sheet';
import { message, messageWith } from '../l10n/strings';
import { createFakeTransport, successOutcome } from './fake_transport';
import {
  FIFTH_CHARACTER_SHEET_ID,
  fifthCharacterSheetPayload,
  fifthCharacterTemplatePayload,
} from './fifth_fixtures';
import { setViewportWidth } from './match_media';
import { renderApp } from './render';
import { startEditing } from './start_editing';

const PHONE = 390;

async function open(options: { width?: number; identity?: Record<string, unknown> } = {}) {
  if (options.width !== undefined) {
    setViewportWidth(options.width);
  }
  const payload = fifthCharacterSheetPayload();
  const data = payload.data as Record<string, unknown>;
  const identity = {
    name: 'Brenna',
    class: 'Ranger',
    subclass: 'Hunter',
    species: 'Human',
    background: 'Outlander',
    level: 5,
    ...options.identity,
  };
  const fake = createFakeTransport(
    successOutcome(fifthCharacterSheetPayload({ data: { ...data, identity } })),
    successOutcome(fifthCharacterTemplatePayload()),
    successOutcome({}),
  );
  renderApp(`/sheets/${FIFTH_CHARACTER_SHEET_ID}`, {
    client: createApiClient({ baseUrl: 'http://api.test', transport: fake.transport }),
  });
  await screen.findByTestId('sheet-play');
  return userEvent.setup();
}

const nameEditor = () => document.querySelector('[data-edit-path="identity.name"]');
const pendingCard = () => screen.queryByTestId('sheet-pending-card');
const summaryButton = () =>
  screen.getByRole('button', {
    name: messageWith('preset.identity.edit', { summary: 'Level 5 · Human Ranger (Hunter)' }),
  });
const panel = (title: 'preset.identity.panel' | 'preset.abilities.panel') =>
  screen.getByRole('dialog', { name: message(title) });
const field = (dialog: HTMLElement, label: string) =>
  within(dialog).getByRole('textbox', { name: label });
const done = (dialog: HTMLElement) =>
  within(dialog).getByRole('button', { name: message('arrange.done') });

describe('the fifth-edition sheet identity on a desktop (LGN-759)', () => {
  it('Edge: empty class, species and subclass leave only the level', async () => {
    await open({ identity: { class: '', subclass: '', species: '' } });

    expect(document.querySelector('.lg-compose-identity__meta')?.textContent).toBe('Level 5');
  });

  it('Edge: a level above the maximum is named beside the field', async () => {
    const user = await open();
    await startEditing();

    await user.click(screen.getByRole('button', { name: /^Level, 5$/ }));
    const input = screen.getByRole('textbox', { name: 'Level' });
    await user.clear(input);
    await user.type(input, '21{Enter}');

    const header = document.querySelector<HTMLElement>('.lg-compose-identity')!;
    expect(
      within(header).getByText(
        messageWith('sheet.bounds.between', { label: 'Level', min: 1, max: 20 }),
      ),
    ).toBeInTheDocument();
  });

  it('Edge: the level field asks for a numeric keyboard', async () => {
    const user = await open();
    await startEditing();

    await user.click(screen.getByRole('button', { name: /^Level, 5$/ }));

    expect(screen.getByRole('textbox', { name: 'Level' })).toHaveAttribute('inputmode', 'numeric');
  });

  it('Edge: the name is never editable in the top bar', async () => {
    await open();
    await startEditing();

    const trail = screen.getByRole('heading', { level: 1, name: 'Brenna' });
    expect(within(trail).queryByRole('button')).not.toBeInTheDocument();
  });

  it('Happy path: the header reads the name and identity, then turns into fields', async () => {
    await open();
    expect(screen.getByText('Level 5 · Human Ranger (Hunter)')).toBeInTheDocument();
    expect(nameEditor()).toBeNull();

    await startEditing();

    for (const path of ['name', 'class', 'subclass', 'species', 'level']) {
      expect(
        document.querySelector(`.lg-compose-identity [data-edit-path="identity.${path}"]`),
      ).not.toBeNull();
    }
  });
});

describe('the grouped panels on a phone (LGN-759)', () => {
  it('Edge: closing the identity panel changes nothing', async () => {
    const user = await open({ width: PHONE });
    await startEditing();
    await user.click(summaryButton());
    const dialog = panel('preset.identity.panel');

    await user.type(field(dialog, 'Class'), ' Errant');
    await user.click(within(dialog).getByRole('button', { name: message('common.cancel') }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(pendingCard()).not.toBeInTheDocument();
    expect(summaryButton()).toBeInTheDocument();
  });

  it.each([
    ['21', messageWith('sheet.bounds.between', { label: 'Level', min: 1, max: 20 })],
    ['abc', messageWith('sheet.number.notNumber', { label: 'Level' })],
  ])('Error: the level %s keeps the panel open and applies nothing', async (typed, copy) => {
    const user = await open({ width: PHONE });
    await startEditing();
    await user.click(summaryButton());
    const dialog = panel('preset.identity.panel');

    await user.clear(field(dialog, 'Level'));
    await user.type(field(dialog, 'Level'), typed);
    await user.click(done(dialog));

    expect(within(dialog).getByRole('alert')).toHaveTextContent(copy);
    expect(pendingCard()).not.toBeInTheDocument();
  });

  it('Error: an ability score that is not a number keeps the panel open', async () => {
    const user = await open({ width: PHONE });
    await startEditing();
    await user.click(
      document.querySelector<HTMLElement>('[data-edit-path="abilities.strength.score"]')!,
    );
    const dialog = panel('preset.abilities.panel');

    await user.clear(field(dialog, 'Strength'));
    await user.type(field(dialog, 'Strength'), 'x');
    await user.click(done(dialog));

    expect(within(dialog).getByRole('alert')).toBeInTheDocument();
    expect(pendingCard()).not.toBeInTheDocument();
  });

  it('Happy path: the identity panel holds six fields and applies the changed ones', async () => {
    const user = await open({ width: PHONE });
    await startEditing();
    await user.click(summaryButton());
    const dialog = panel('preset.identity.panel');
    expect(within(dialog).getAllByRole('textbox')).toHaveLength(6);

    await user.clear(field(dialog, 'Name'));
    await user.type(field(dialog, 'Name'), 'Strider{Enter}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(pendingCard()).toBeInTheDocument();
  });

  it('Happy path: tapping a score opens all six, focused on the tapped one', async () => {
    const user = await open({ width: PHONE });
    await startEditing();

    await user.click(
      document.querySelector<HTMLElement>('[data-edit-path="abilities.wisdom.score"]')!,
    );

    const dialog = panel('preset.abilities.panel');
    expect(within(dialog).getAllByRole('textbox')).toHaveLength(6);
    expect(field(dialog, 'Wisdom')).toHaveFocus();
  });

  it('Happy path: Done applies the typed level and score as numbers', async () => {
    const user = await open({ width: PHONE });
    await startEditing();
    await user.click(summaryButton());
    const identity = panel('preset.identity.panel');
    await user.clear(field(identity, 'Level'));
    await user.type(field(identity, 'Level'), '6');
    await user.click(done(identity));

    const strength = () =>
      document.querySelector<HTMLElement>('[data-edit-path="abilities.strength.score"]')!;
    await user.click(strength());
    const scores = panel('preset.abilities.panel');
    await user.clear(field(scores, 'Strength'));
    await user.type(field(scores, 'Strength'), '17');
    await user.click(done(scores));

    expect(strength()).toHaveTextContent('17');
    expect(
      screen.getByRole('button', {
        name: messageWith('preset.identity.edit', { summary: 'Level 6 · Human Ranger (Hunter)' }),
      }),
    ).toBeInTheDocument();
  });

  it('Edge: the demo keeps one editor per score on a phone', async () => {
    setViewportWidth(PHONE);
    const user = userEvent.setup();
    render(<FifthDemoSheet />);
    await user.click(document.getElementById('sheet-edit-toggle') as HTMLElement);

    await user.click(
      document.querySelector<HTMLElement>('[data-edit-path="abilities.strength.score"]')!,
    );

    expect(
      screen.queryByRole('dialog', { name: message('preset.abilities.panel') }),
    ).not.toBeInTheDocument();
  });

  it('Edge: an unsaved rename is exposed to assistive technology on a desktop', async () => {
    const user = await open();
    await startEditing();
    await user.click(screen.getByRole('button', { name: /^Name, Brenna$/ }));
    await user.clear(screen.getByRole('textbox', { name: 'Name' }));
    await user.type(screen.getByRole('textbox', { name: 'Name' }), 'Strider{Enter}');
    await user.click(screen.getByRole('button', { name: message('sheet.editDone') }));

    expect(document.querySelector('.lg-compose-identity__name')).not.toHaveAttribute('aria-hidden');
  });

  it('Edge: an unsaved name shows in the phone header, since the top bar keeps the saved one', async () => {
    const user = await open({ width: PHONE });
    await startEditing();
    expect(document.querySelector('.lg-compose-identity__name')).toBeNull();

    await user.click(summaryButton());
    const dialog = panel('preset.identity.panel');
    await user.clear(field(dialog, 'Name'));
    await user.type(field(dialog, 'Name'), 'Strider{Enter}');

    expect(document.querySelector('.lg-compose-identity__name')).toHaveTextContent('Strider');
  });
});
