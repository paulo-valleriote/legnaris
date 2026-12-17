import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import { message, messageWith } from '../l10n/strings';
import { leaveIsGuarded } from '../shell/leave_guard';
import { viewStorageKey } from '../sheet/view_store';
import type { MemoryViewStorage } from './view_storage';
import { createMemoryViewStorage } from './view_storage';
import { createArrangeStub } from './arrange_stub';
import type { ArrangeStubOptions } from './arrange_stub';
import { createFakeTransport, successOutcome } from './fake_transport';
import { renderApp } from './render';
import { SHEET_ID, sheetPayload, templateDetailPayload } from './sheet_fixtures';

const SHEET_URL = `/sheets/${SHEET_ID}`;
const BASE_URL = 'http://api.test';

const PINS = { section_order: [], pinned: ['alpha.two', 'beta.note', 'alpha.one'] };

async function open(
  options: ArrangeStubOptions = {},
  extra: { viewStorage?: MemoryViewStorage } = {},
) {
  const stub = createArrangeStub(options);
  const user = userEvent.setup();
  const viewStorage = extra.viewStorage ?? createMemoryViewStorage();
  const view = renderApp(SHEET_URL, {
    client: createApiClient({ baseUrl: BASE_URL, transport: stub.transport }),
    viewStorage,
  });
  await screen.findByTestId('sheet-name');
  return { stub, user, ...view };
}

const button = (name: string) => screen.getByRole('button', { name });
const toggle = (label: string | RegExp) => {
  const found = screen
    .getAllByRole('button', { name: label })
    .find((candidate) => candidate.classList.contains('lg-section__toggle'));
  if (found === undefined) {
    throw new Error(`no Section title control named ${String(label)}`);
  }
  return found;
};
const tab = (label: string) => screen.getByRole('tab', { name: new RegExp(`^${label}`) });
const tabLabels = () =>
  within(screen.getByRole('tablist', { name: message('sheet.sections') }))
    .getAllByRole('tab')
    .map((element) => element.textContent);
const filter = () => screen.getByRole('button', { name: message('sheet.pinnedOnly') });
const sectionKeys = () =>
  Array.from(document.querySelectorAll<HTMLElement>('[data-section-key]')).map(
    (element) => element.dataset.sectionKey,
  );
const rowKeys = (scope: ParentNode = document) =>
  Array.from(scope.querySelectorAll<HTMLElement>('[data-row-key]')).map(
    (element) => element.dataset.rowKey,
  );

let scrollIntoView: ReturnType<typeof vi.fn>;

beforeEach(() => {
  scrollIntoView = vi.fn();
  Element.prototype.scrollIntoView =
    scrollIntoView as unknown as typeof Element.prototype.scrollIntoView;
});

afterEach(() => {
  Reflect.deleteProperty(Element.prototype, 'scrollIntoView');
});

describe('the tab bar is drawn only when it has something to say', () => {
  it('Edge: a template with no Section draws no tab bar and no strip', async () => {
    await open({
      template: {
        id: 'plain_v1',
        name: 'Empty',
        default: true,
        kinds: ['character', 'npc', 'enemy'],
        fields: {},
      },
    });

    expect(screen.queryByTestId('section-strip')).not.toBeInTheDocument();
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument();
  });

  it('Edge: one Section draws the filter and no tabs', async () => {
    await open({
      template: {
        id: 'plain_v1',
        name: 'One',
        default: true,
        kinds: ['character', 'npc', 'enemy'],
        fields: {
          alpha: {
            label: 'Alpha',
            children: {
              one: { schema: { type: 'number', label: 'One', is_editable: true, default: 0 } },
            },
          },
        },
      },
    });

    expect(screen.getByTestId('section-strip')).toBeInTheDocument();
    expect(filter()).toBeInTheDocument();
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: message('sheet.collapseAll') }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: one tab per Section, in the order drawn', async () => {
    await open({ layout: { section_order: ['gamma'], pinned: [] } });

    expect(tabLabels()).toEqual(['Gamma', 'Alpha', 'Beta']);
    expect(filter()).toHaveAttribute('aria-pressed', 'false');
  });

  it('Edge: only the active Section is in the DOM', async () => {
    await open();

    expect(sectionKeys()).toEqual(['alpha']);
    expect(tab('Alpha')).toHaveAttribute('aria-selected', 'true');
    expect(tab('Beta')).toHaveAttribute('aria-selected', 'false');
  });

  it('Happy path: a click on a tab shows only its Section', async () => {
    const { user } = await open();

    await user.click(tab('Beta'));

    expect(sectionKeys()).toEqual(['beta']);
    expect(tab('Beta')).toHaveAttribute('aria-selected', 'true');
  });

  it('Edge: arrow keys move to the next tab and select it', async () => {
    const { user } = await open();
    tab('Alpha').focus();

    await user.keyboard('{ArrowRight}');

    expect(tab('Beta')).toHaveAttribute('aria-selected', 'true');
    expect(sectionKeys()).toEqual(['beta']);
  });

  it('Happy path: the selected tab survives a remount', async () => {
    const storage = createMemoryViewStorage();
    const first = await open({}, { viewStorage: storage });
    await first.user.click(tab('Gamma'));
    first.unmount();

    await open({}, { viewStorage: storage });

    expect(tab('Gamma')).toHaveAttribute('aria-selected', 'true');
    expect(sectionKeys()).toEqual(['gamma']);
  });

  it('Edge: Arrange draws no tabs and no filter, then the same tab returns on cancel', async () => {
    const { user } = await open();
    await user.click(tab('Beta'));

    await user.click(screen.getByRole('button', { name: message('arrange.start') }));

    expect(screen.queryByRole('tablist')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: message('sheet.pinnedOnly') })).toBeNull();
    expect(sectionKeys()).toEqual(['alpha', 'beta', 'gamma']);

    await user.click(screen.getByRole('button', { name: message('arrange.cancel') }));

    expect(tab('Beta')).toHaveAttribute('aria-selected', 'true');
    expect(sectionKeys()).toEqual(['beta']);
  });
});

describe('collapsing Sections', () => {
  it('Happy path: collapse hides the rows without unmounting them and persists across a remount', async () => {
    const storage = createMemoryViewStorage();
    const first = await open({}, { viewStorage: storage });

    await first.user.click(toggle('Alpha'));

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'false');
    expect(document.querySelector('[data-section-key="alpha"] .lg-section__rows')).toHaveAttribute(
      'hidden',
    );
    expect(rowKeys()).toContain('alpha.one');
    expect(JSON.parse(storage.records.get(viewStorageKey(SHEET_ID)) ?? 'null')).toEqual({
      v: 2,
      collapsed: ['alpha'],
      onlyPinned: false,
      explainerSeen: false,
      settingsOpen: false,
      activeTab: null,
    });
    first.unmount();

    await open({}, { viewStorage: storage });

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'false');
  });

  it('Edge: collapse and filter changes send no request, never count as unsaved work and never guard a leave', async () => {
    const { stub, user } = await open();
    const before = stub.requests.length;

    await user.click(toggle('Alpha'));
    await user.click(button(message('sheet.collapseAll')));
    await user.click(button(message('sheet.expandAll')));
    await user.click(filter());
    await user.click(filter());

    expect(stub.requests).toHaveLength(before);
    expect(screen.queryByTestId('sheet-status')).not.toBeInTheDocument();
    expect(leaveIsGuarded()).toBe(false);
    expect(screen.getByRole('button', { name: message('sheet.save') })).toBeDisabled();
  });

  it('Edge: a stored key the Template no longer has is ignored', async () => {
    const storage = createMemoryViewStorage({
      [viewStorageKey(SHEET_ID)]: JSON.stringify({ v: 1, collapsed: ['ghost', 'beta', 'beta'] }),
    });

    const { user } = await open({}, { viewStorage: storage });

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'true');
    await user.click(tab('Beta'));
    expect(toggle('Beta')).toHaveAttribute('aria-expanded', 'false');
  });

  it('Edge: corrupt stored JSON falls back to everything expanded', async () => {
    const { user } = await open(
      {},
      { viewStorage: createMemoryViewStorage({ [viewStorageKey(SHEET_ID)]: '{nope' }) },
    );

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'true');
    await user.click(tab('Beta'));
    expect(toggle('Beta')).toHaveAttribute('aria-expanded', 'true');
  });

  it('Edge: a storage that always throws still lets the Sections collapse in memory', async () => {
    const { user } = await open({}, { viewStorage: createMemoryViewStorage({}, { throws: true }) });

    await user.click(toggle('Alpha'));

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'false');
  });

  it('Edge: another sheet remembers its own collapsed Sections', async () => {
    const storage = createMemoryViewStorage({
      [viewStorageKey('another-sheet')]: JSON.stringify({ v: 1, collapsed: ['alpha'] }),
    });

    await open({}, { viewStorage: storage });

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'true');
  });

  it('Edge: Collapse all collapses every Section and the same button then reads Expand all', async () => {
    const storage = createMemoryViewStorage();
    const { user } = await open({}, { viewStorage: storage });

    await user.click(button(message('sheet.collapseAll')));

    expect(JSON.parse(storage.records.get(viewStorageKey(SHEET_ID)) ?? 'null').collapsed).toEqual(
      expect.arrayContaining(['alpha', 'beta', 'gamma']),
    );
    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'false');
    expect(
      screen.queryByRole('button', { name: message('sheet.collapseAll') }),
    ).not.toBeInTheDocument();

    await user.click(button(message('sheet.expandAll')));

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'true');
  });

  it('Edge: collapse is unavailable while arranging and restored on leaving Arrange mode', async () => {
    const { user } = await open();
    await user.click(toggle('Alpha'));

    await user.click(screen.getByRole('button', { name: message('arrange.start') }));

    expect(
      screen.queryByRole('button', { name: message('sheet.collapseAll') }),
    ).not.toBeInTheDocument();
    expect(document.querySelector('.lg-section__rows[hidden]')).toBeNull();

    await user.click(screen.getByRole('button', { name: message('arrange.cancel') }));

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'false');
  });

  it('Edge: a typed value survives a collapse and an expand and still saves as one edit', async () => {
    const { user } = await open();
    const field = screen.getByRole('textbox', { name: 'One' });
    await user.clear(field);
    await user.type(field, '12');

    await user.click(toggle('Alpha'));
    await user.click(toggle('Alpha'));

    expect(screen.getByRole('textbox', { name: 'One' })).toBe(field);
    expect(field).toHaveValue('12');
    expect(screen.getByRole('button', { name: message('sheet.save') })).toBeEnabled();
  });
});

describe('the pinned filter', () => {
  it('Edge: it starts off when nothing is remembered for this sheet', async () => {
    await open({ layout: PINS });

    expect(filter()).toHaveAttribute('aria-pressed', 'false');
    expect(sectionKeys()).toEqual(['alpha']);
  });

  it('Edge: with nothing pinned it explains itself and offers Edit pins', async () => {
    const { user } = await open();

    await user.click(filter());

    expect(screen.getByText(message('sheet.pinnedEmpty'))).toBeInTheDocument();
    expect(rowKeys()).toEqual([]);
    expect(screen.getAllByRole('button', { name: message('sheet.editPins') })).toHaveLength(1);
  });

  it('Edge: Edit pins enters pin mode and Done returns to the empty filter', async () => {
    const { user, stub } = await open();
    await user.click(filter());

    await user.click(screen.getByRole('button', { name: message('sheet.editPins') }));

    expect(screen.getByRole('button', { name: message('arrange.done') })).toBeInTheDocument();
    expect(sectionKeys()).toEqual(['alpha', 'beta', 'gamma']);
    expect(screen.getAllByRole('button', { name: /^Pin (?!rows$)/ })).toHaveLength(7);

    await user.click(screen.getByRole('button', { name: message('arrange.done') }));

    expect(filter()).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByText(message('sheet.pinnedEmpty'))).toBeInTheDocument();
    expect(stub.puts()).toHaveLength(0);
  });

  it('Happy path: with pins it draws only the pinned Rows of the Sections that have any, as tabs', async () => {
    const { user } = await open({ layout: PINS });

    await user.click(filter());

    expect(tabLabels()).toEqual(['Alpha', 'Beta']);
    expect(rowKeys()).toEqual(['alpha.two', 'alpha.one']);
    expect(document.querySelector('.lg-section__toggle')).toBeNull();
    expect(
      screen.queryByRole('button', { name: message('sheet.collapseAll') }),
    ).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: message('sheet.editPins') })).toBeInTheDocument();
  });

  it('Edge: the toggle is announced once through the shared polite region, both ways', async () => {
    const { user } = await open({ layout: PINS });
    const live = screen.getByTestId('arrange-live');

    await user.click(filter());
    expect(live).toHaveTextContent(messageWith('sheet.pinnedShowing', { count: 3 }));

    await user.click(filter());
    expect(live).toHaveTextContent(message('sheet.pinnedShowingAll'));
  });

  it('Edge: a collapsed Section stays collapsed through the filter', async () => {
    const { user } = await open({ layout: PINS });
    await user.click(toggle('Alpha'));

    await user.click(filter());
    await user.click(filter());

    expect(toggle('Alpha')).toHaveAttribute('aria-expanded', 'false');
  });

  it('Happy path: Edit pins with pins enters pin mode and Done leaves it back on the filter', async () => {
    const { user, stub } = await open({ layout: PINS });
    await user.click(filter());

    await user.click(screen.getByRole('button', { name: message('sheet.editPins') }));
    expect(sectionKeys()).toEqual(['alpha', 'beta', 'gamma']);
    await user.click(screen.getByRole('button', { name: message('arrange.done') }));

    expect(filter()).toBeEnabled();
    expect(filter()).toHaveAttribute('aria-pressed', 'true');
    expect(tabLabels()).toEqual(['Alpha', 'Beta']);
    expect(stub.puts()).toHaveLength(0);
  });

  it('Edge: unpinning every Row in Arrange mode and finishing leaves the filter on with its empty state', async () => {
    const { user, stub } = await open({ layout: { section_order: [], pinned: ['alpha.one'] } });
    await user.click(filter());
    await user.click(screen.getByRole('button', { name: message('sheet.editPins') }));

    await user.click(screen.getByRole('button', { name: 'Pin One' }));
    await user.click(screen.getByRole('button', { name: message('arrange.done') }));
    await waitFor(() => expect(stub.puts()).toHaveLength(1));

    expect(screen.getByText(message('sheet.pinnedEmpty'))).toBeInTheDocument();
    expect(filter()).toHaveAttribute('aria-pressed', 'true');
    expect(JSON.parse(stub.puts()[0].body ?? '')).toEqual({ layout: null });
  });
});

describe('the view and the value cycle stay apart', () => {
  async function openWithPreview(layout?: unknown) {
    const user = userEvent.setup();
    const fake = createFakeTransport(
      successOutcome(sheetPayload(layout === undefined ? {} : { layout })),
      successOutcome(templateDetailPayload()),
      successOutcome({ derived: { total: 5 } }),
    );
    renderApp(SHEET_URL, {
      client: createApiClient({ baseUrl: BASE_URL, transport: fake.transport }),
    });
    const level = await screen.findByRole('textbox', { name: 'Level' });
    await user.clear(level);
    await user.type(level, '4');
    return { user, fake };
  }

  it('Happy path: a tab that holds preview marks says how many Rows changed', async () => {
    const { user } = await openWithPreview();
    await user.click(screen.getByRole('button', { name: message('sheet.preview') }));
    await screen.findByTestId('sheet-status');

    expect(tab('Derived')).toHaveTextContent('1 recalculated');
    expect(tab('Ability')).not.toHaveTextContent('recalculated');
  });

  it('Edge: Jump to first opens the tab holding the first recalculated Row and focuses it', async () => {
    const { user } = await openWithPreview();
    await user.click(screen.getByRole('button', { name: message('sheet.preview') }));
    await screen.findByTestId('sheet-status');

    await user.click(screen.getByRole('button', { name: message('sheet.jumpToFirstName') }));

    expect(tab('Derived')).toHaveAttribute('aria-selected', 'true');
    expect(document.querySelector('[data-row-key="derived.total"]')).toHaveFocus();
  });

  it('Edge: Jump to first turns the pinned filter off when the Row is not drawn under it', async () => {
    const { user } = await openWithPreview({
      section_order: [],
      pinned: ['identity.characterName'],
    });
    await user.click(screen.getByRole('button', { name: message('sheet.preview') }));
    await screen.findByTestId('sheet-status');
    await user.click(filter());
    expect(document.querySelector('[data-row-key="derived.total"]')).toBeNull();

    await user.click(screen.getByRole('button', { name: message('sheet.jumpToFirstName') }));

    expect(filter()).toHaveAttribute('aria-pressed', 'false');
    expect(document.querySelector('[data-row-key="derived.total"]')).toHaveFocus();
  });

  it('Edge: Ctrl+S still saves the values, with the filter on', async () => {
    const { user, fake } = await openWithPreview();
    await user.click(filter());

    await act(async () => {
      await user.keyboard('{Control>}s{/Control}');
    });

    await waitFor(() =>
      expect(fake.requests.some((request) => request.method === 'PATCH')).toBe(true),
    );
  });
});
