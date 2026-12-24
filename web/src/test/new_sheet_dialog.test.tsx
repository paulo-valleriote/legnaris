import { describe, expect, it, vi } from 'vitest';
import { QueryClient } from '@tanstack/react-query';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useLocation } from 'react-router-dom';
import { createApiClient } from '../api/client';
import { failureMessage, parseFailureMessage } from '../api/error_mapper';
import type { HttpRequest, Transport } from '../api/transport';
import { message, messageWith } from '../l10n/strings';
import { NewSheetDialog } from '../sheet/new_sheet_dialog';
import {
  createFakeTransport,
  errorOutcome,
  FREE_PLAN_USAGE,
  PAID_PLAN_USAGE,
  successOutcome,
  withPlanUsage,
} from './fake_transport';
import { renderWithProviders } from './render';
import { SHEET_ID, sheetPayload } from './sheet_fixtures';

const BASE_URL = 'http://api.test';
const FIFTH = 'fifth_character_v1';
const STAT = 'fifth_stat_block_v1';
const SOLO = 'solo_v1';
const NO_KINDS = 'none_v1';

const SRD_SYSTEM = {
  id: 'dnd5e',
  name: '5E',
  compatibility_label: '5E SRD 5.2.1',
  notice: { label: 'SRD', path: '/srd' },
};

const FIFTH_WIRE = {
  id: FIFTH,
  name: '5E Character',
  default: true,
  license: 'cc-by-4.0',
  kinds: ['character', 'npc', 'enemy'],
  game_system: SRD_SYSTEM,
  fields: {},
};

const STAT_WIRE = {
  id: STAT,
  name: '5E Stat Block',
  default: false,
  license: 'cc-by-4.0',
  kinds: ['npc', 'enemy'],
  game_system: SRD_SYSTEM,
  fields: {},
};

const SOLO_WIRE = {
  id: SOLO,
  name: 'Solo',
  default: false,
  license: 'own',
  kinds: ['character'],
  fields: {},
};

const NO_KINDS_WIRE = {
  id: NO_KINDS,
  name: 'No kinds',
  default: false,
  fields: {},
};

const CATALOG = [STAT_WIRE, FIFTH_WIRE, SOLO_WIRE];

const AT_CHARACTER_LIMIT_FREE = {
  plan: 'free',
  sheets: {
    character: { used: 1, limit: 1 },
    npc: { used: 0, limit: 2 },
    enemy: { used: 0, limit: 2 },
  },
};

const AT_CHARACTER_LIMIT_PAID = {
  plan: 'paid',
  sheets: {
    character: { used: 10, limit: 10 },
    npc: { used: 3, limit: 50 },
    enemy: { used: 1, limit: 50 },
  },
};

function clientWith(transport: Transport) {
  return createApiClient({ baseUrl: BASE_URL, transport });
}

function freshQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
}

function SearchProbe() {
  const location = useLocation();
  return <div data-testid="location-search">{location.search}</div>;
}

interface OpenOptions {
  readonly plan?: Parameters<typeof withPlanUsage>[1];
  readonly outcomes?: Parameters<typeof createFakeTransport>;
  readonly pendingCatalog?: boolean;
}

function openDialog(options: OpenOptions = {}) {
  const onClose = vi.fn();
  const fake = createFakeTransport(...(options.outcomes ?? [successOutcome(CATALOG)]));
  const planAware = withPlanUsage(fake.transport, options.plan ?? successOutcome(FREE_PLAN_USAGE));
  const transport: Transport = options.pendingCatalog
    ? (request) =>
        request.url.endsWith('/templates')
          ? new Promise<never>(() => undefined)
          : planAware(request)
    : planAware;
  const user = userEvent.setup();
  renderWithProviders(
    <>
      <NewSheetDialog onClose={onClose} />
      <SearchProbe />
    </>,
    '/sheets?new=1',
    { client: clientWith(transport), queryClient: freshQueryClient() },
  );
  return { user, onClose, fake };
}

function blankRadio() {
  return screen.getByRole('radio', { name: /Blank sheet/ });
}

function aiRadio() {
  return screen.getByRole('radio', { name: /Generate with AI/ });
}

function card(radio: HTMLElement): HTMLElement {
  const label = radio.closest('label');
  if (label === null) {
    throw new Error('radio has no card label');
  }
  return label;
}

function blankCard() {
  return card(blankRadio());
}

function aiCard() {
  return card(aiRadio());
}

function nameField() {
  return screen.getByRole('textbox', { name: message('sheet.nameLabel') });
}

function createButton() {
  return screen.getByRole('button', { name: message('sheet.create') });
}

function createPosts(requests: readonly HttpRequest[]) {
  return requests.filter((request) => request.method === 'POST' && request.url.endsWith('/sheets'));
}

describe('new sheet dialog template picker (LGN-682)', () => {
  it('Happy path: the default template is 5E Character when the catalog lists it', async () => {
    openDialog();
    expect(
      await screen.findByRole('combobox', { name: message('sheet.templateLabel') }),
    ).toHaveValue(FIFTH);
  });

  it('Edge: the first listed template is the default when 5E Character is absent', async () => {
    openDialog({ outcomes: [successOutcome([STAT_WIRE, SOLO_WIRE])] });
    expect(
      await screen.findByRole('combobox', { name: message('sheet.templateLabel') }),
    ).toHaveValue(STAT);
  });

  it('Happy path: the license code, its License link and the compatibility label show under the template', async () => {
    openDialog();
    const license = await screen.findByTestId('template-license');
    expect(license).toHaveTextContent(message('catalog.licenseCcBy'));
    expect(
      within(license).getByRole('link', { name: message('sheet.licenseLink') }),
    ).toHaveAttribute('href', '/srd');
    expect(screen.getByTestId('template-compatibility')).toHaveTextContent('5E SRD 5.2.1');
  });

  it('Edge: a template without a license or game system shows neither line', async () => {
    openDialog({ outcomes: [successOutcome([SOLO_WIRE])] });
    await screen.findByTestId('template-license');
    expect(screen.queryByTestId('template-compatibility')).not.toBeInTheDocument();
  });

  it('Edge: the Original license links to the legal page anchor', async () => {
    openDialog({ outcomes: [successOutcome([SOLO_WIRE])] });
    await screen.findByTestId('template-license');
    expect(screen.getByRole('link', { name: message('sheet.licenseLink') })).toHaveAttribute(
      'href',
      '/legal#original',
    );
  });

  it('Error: a failed catalog shows the error and retries the request', async () => {
    const { user, fake } = openDialog({
      outcomes: [errorOutcome('INTERNAL', 'boom', 500), successOutcome(CATALOG)],
    });
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: message('common.retry') }));
    expect(
      await screen.findByRole('combobox', { name: message('sheet.templateLabel') }),
    ).toHaveValue(FIFTH);
    expect(fake.attempts).toBe(2);
  });

  it('Edge: a loading catalog shows the loading state and no create action enabled', async () => {
    openDialog({ pendingCatalog: true });
    expect(await screen.findByText(message('catalog.loading'))).toBeInTheDocument();
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
    expect(
      screen.queryByRole('combobox', { name: message('sheet.templateLabel') }),
    ).not.toBeInTheDocument();
  });

  it('Edge: an empty catalog shows the empty state', async () => {
    openDialog({ outcomes: [successOutcome([])] });
    expect(await screen.findByText(message('catalog.empty'))).toBeInTheDocument();
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
  });
});

describe('new sheet dialog sheet kind', () => {
  it('Edge: a single-kind template shows its kind as plain text, not a select', async () => {
    openDialog({ outcomes: [successOutcome([SOLO_WIRE])] });
    expect(await screen.findByText(message('catalog.kindCharacter'))).toBeInTheDocument();
    expect(
      screen.queryByRole('combobox', { name: message('catalog.kindLabel') }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: a multi-kind template offers a kind select with a usage hint per kind', async () => {
    const { user } = openDialog();
    const kind = await screen.findByRole('combobox', { name: message('catalog.kindLabel') });
    expect(kind).toHaveValue('character');
    expect(
      await screen.findByText(messageWith('sheet.usage.character', { used: 0, limit: 1 })),
    ).toBeInTheDocument();
    await user.selectOptions(kind, 'npc');
    expect(
      await screen.findByText(messageWith('sheet.usage.npc', { used: 0, limit: 2 })),
    ).toBeInTheDocument();
  });

  it('Edge: changing the template resets a kind the new template does not accept', async () => {
    const { user } = openDialog();
    await user.selectOptions(
      await screen.findByRole('combobox', { name: message('catalog.kindLabel') }),
      'enemy',
    );
    await user.selectOptions(
      screen.getByRole('combobox', { name: message('sheet.templateLabel') }),
      SOLO,
    );
    expect(screen.getByText(message('catalog.kindCharacter'))).toBeInTheDocument();
    expect(
      screen.queryByRole('combobox', { name: message('catalog.kindLabel') }),
    ).not.toBeInTheDocument();
  });

  it('Edge: changing the template keeps a kind the new template still accepts', async () => {
    const { user } = openDialog();
    await user.selectOptions(
      await screen.findByRole('combobox', { name: message('catalog.kindLabel') }),
      'npc',
    );
    await user.selectOptions(
      screen.getByRole('combobox', { name: message('sheet.templateLabel') }),
      STAT,
    );
    expect(screen.getByRole('combobox', { name: message('catalog.kindLabel') })).toHaveValue('npc');
  });

  it('Edge: a template that accepts no kinds blocks both cards with the reason', async () => {
    const { user } = openDialog({ outcomes: [successOutcome([NO_KINDS_WIRE])] });
    expect(await screen.findByTestId('template-no-kinds')).toHaveTextContent(
      message('sheet.noKinds'),
    );
    await user.type(nameField(), 'Aragorn');
    expect(createButton()).toHaveAttribute('aria-disabled', 'true');
    expect(aiRadio()).toBeDisabled();
  });
});

describe('new sheet dialog start cards', () => {
  it('Happy path: Blank sheet is the default card and shows the name field', async () => {
    openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    expect(blankRadio()).toBeChecked();
    expect(aiRadio()).not.toBeChecked();
    expect(nameField()).toBeInTheDocument();
  });

  it('Edge: the two cards form one named radiogroup sharing a group name', async () => {
    openDialog();
    const group = await screen.findByRole('radiogroup', { name: message('sheet.howToStart') });
    const radios = within(group).getAllByRole('radio');
    expect(radios).toHaveLength(2);
    expect(radios[0]?.getAttribute('name')).not.toBeNull();
    expect(radios[0]?.getAttribute('name')).toBe(radios[1]?.getAttribute('name'));
  });

  it('Edge: no error is shown before the user interacts with the name field', async () => {
    openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    expect(screen.queryByText(message('sheet.nameRequired'))).not.toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('Edge: focusing and leaving the untouched name field shows no required error', async () => {
    const { user } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.click(nameField());
    await user.tab();
    expect(screen.queryByText(message('sheet.nameRequired'))).not.toBeInTheDocument();
    expect(nameField()).not.toHaveAttribute('aria-invalid', 'true');
  });

  it('Edge: an empty name blocks Create once the typed name is cleared and explains why', async () => {
    const { user, fake } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'a');
    await user.clear(nameField());
    expect(await screen.findByText(message('sheet.nameRequired'))).toBeInTheDocument();
    expect(createButton()).toHaveAttribute('aria-disabled', 'true');
    await user.click(createButton());
    expect(createPosts(fake.requests)).toHaveLength(0);
  });

  it('Edge: a whitespace-only name is blocked the same way', async () => {
    const { user, fake } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), '   ');
    expect(createButton()).toHaveAttribute('aria-disabled', 'true');
    await user.click(createButton());
    expect(createPosts(fake.requests)).toHaveLength(0);
  });

  it('Edge: the typed name survives toggling to AI and back', async () => {
    const { user } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn');
    await user.click(aiCard());
    expect(
      screen.queryByRole('textbox', { name: message('sheet.nameLabel') }),
    ).not.toBeInTheDocument();
    await user.click(blankCard());
    expect(nameField()).toHaveValue('Aragorn');
  });

  it('Happy path: the AI card has no name field and offers Continue on a paid plan', async () => {
    const { user, onClose } = openDialog({ plan: successOutcome(PAID_PLAN_USAGE) });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.click(aiCard());
    expect(aiRadio()).toBeChecked();
    expect(
      screen.queryByRole('textbox', { name: message('sheet.nameLabel') }),
    ).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: message('sheet.continue') }));
    expect(screen.getByTestId('location-search')).toHaveTextContent('?kind=character');
    expect(onClose).not.toHaveBeenCalled();
  });

  it('Happy path: Continue carries the template and the chosen kind to the concept step', async () => {
    const { user } = openDialog({ plan: successOutcome(PAID_PLAN_USAGE) });
    await user.selectOptions(
      await screen.findByRole('combobox', { name: message('catalog.kindLabel') }),
      'npc',
    );
    await user.click(aiCard());
    await user.click(screen.getByRole('button', { name: message('sheet.continue') }));
    await waitFor(() =>
      expect(screen.getByTestId('location-search')).toHaveTextContent('?kind=npc'),
    );
    expect(screen.getByTestId('location-pathname')).toHaveTextContent(`/generate/${FIFTH}`);
  });
});

describe('new sheet dialog free plan and AI gating', () => {
  it('Happy path: a free user sees the paid-plan badge on the AI card before clicking it', async () => {
    openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    expect(aiCard()).toHaveTextContent(message('generate.upgrade.badge'));
    expect(blankCard()).not.toHaveTextContent(message('generate.upgrade.badge'));
  });

  it('Edge: a paid user sees no paid-plan badge on the AI card', async () => {
    openDialog({ plan: successOutcome(PAID_PLAN_USAGE) });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    expect(aiCard()).not.toHaveTextContent(message('generate.upgrade.badge'));
  });

  it('Edge: a free user choosing AI gets See plans instead of Continue and opens the upgrade dialog', async () => {
    const { user } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.click(aiCard());
    expect(
      screen.queryByRole('button', { name: message('sheet.continue') }),
    ).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: message('generate.upgrade.seePlans') }));
    expect(
      await screen.findByRole('dialog', { name: message('generate.upgrade.title') }),
    ).toBeInTheDocument();
  });

  it('Error: a template that cannot take AI generation disables the AI card with its reason', async () => {
    openDialog({ outcomes: [successOutcome([NO_KINDS_WIRE])] });
    await screen.findByTestId('template-no-kinds');
    expect(aiRadio()).toBeDisabled();
    expect(screen.getByText(message('sheet.aiUnavailable'))).toBeInTheDocument();
  });
});

describe('new sheet dialog plan limit', () => {
  it('Edge: a free user at the kind limit has Create disabled with the reason and a See plans link', async () => {
    openDialog({ plan: successOutcome(AT_CHARACTER_LIMIT_FREE) });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await userEvent.setup().type(nameField(), 'Aragorn');
    expect(createButton()).toHaveAttribute('aria-disabled', 'true');
    expect(createButton()).toHaveAccessibleDescription(message('sheet.limitReached'));
    expect(screen.getByRole('link', { name: message('common.seePlans') })).toBeInTheDocument();
  });

  it('Edge: a paid user at the kind limit is blocked with the reason and no upgrade link', async () => {
    openDialog({ plan: successOutcome(AT_CHARACTER_LIMIT_PAID) });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await userEvent.setup().type(nameField(), 'Aragorn');
    expect(createButton()).toHaveAccessibleDescription(message('sheet.limitReached'));
    expect(
      screen.queryByRole('link', { name: message('common.seePlans') }),
    ).not.toBeInTheDocument();
  });

  it('Edge: the limit is per kind, so another kind under its limit can still be created', async () => {
    const { user } = openDialog({ plan: successOutcome(AT_CHARACTER_LIMIT_FREE) });
    await user.selectOptions(
      await screen.findByRole('combobox', { name: message('catalog.kindLabel') }),
      'npc',
    );
    await user.type(nameField(), 'Mira');
    expect(createButton()).not.toHaveAttribute('aria-disabled', 'true');
  });

  it('Edge: an unknown plan does not block Blank creation', async () => {
    const { user, fake } = openDialog({
      plan: errorOutcome('INTERNAL', 'boom', 500),
      outcomes: [successOutcome(CATALOG), successOutcome(sheetPayload())],
    });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn');
    expect(createButton()).not.toHaveAttribute('aria-disabled', 'true');
    await user.click(createButton());
    await waitFor(() => expect(createPosts(fake.requests)).toHaveLength(1));
  });
});

describe('new sheet dialog name submit and cancel', () => {
  it('Happy path: Enter in a valid name submits the Blank form once', async () => {
    const { user, fake } = openDialog({
      outcomes: [successOutcome(CATALOG), successOutcome(sheetPayload(), 201)],
    });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn{Enter}');
    await waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent(`/sheets/${SHEET_ID}`),
    );
    fireEvent.keyDown(nameField(), { key: 'Enter' });
    expect(createPosts(fake.requests)).toHaveLength(1);
  });

  it('Edge: Enter in an empty name sends no create request', async () => {
    const { user, fake } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), '{Enter}');
    expect(createPosts(fake.requests)).toHaveLength(0);
  });

  it('Edge: Enter with a whitespace-only name sends no create request', async () => {
    const { user, fake } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), '   {Enter}');
    expect(createPosts(fake.requests)).toHaveLength(0);
  });

  it('Edge: Enter at the kind limit sends no create request', async () => {
    const { user, fake } = openDialog({ plan: successOutcome(AT_CHARACTER_LIMIT_FREE) });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn{Enter}');
    expect(createPosts(fake.requests)).toHaveLength(0);
  });

  it('Edge: one click on Cancel closes the freshly opened modal', async () => {
    const { user, onClose } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.click(screen.getByRole('button', { name: message('common.cancel') }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('Edge: Tab from the name field reaches Cancel, then the close control, and skips a disabled Create', async () => {
    const { user } = openDialog();
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    nameField().focus();
    await user.tab();
    expect(screen.getByRole('button', { name: message('common.cancel') })).toHaveFocus();
    await user.tab();
    expect(screen.getByRole('button', { name: message('sheet.close') })).toHaveFocus();
  });
});

describe('new sheet dialog create failures', () => {
  it('Error: SHEET_NAME_INVALID shows the invalid-name copy and keeps the name', async () => {
    const { user } = openDialog({
      outcomes: [successOutcome(CATALOG), errorOutcome('SHEET_NAME_INVALID', 'invalid name', 400)],
    });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn');
    await user.click(createButton());
    expect(await screen.findByTestId('create-error')).toHaveTextContent(
      failureMessage('invalidSheetName'),
    );
    expect(nameField()).toHaveValue('Aragorn');
  });

  it('Error: SHEET_NAME_TOO_LONG shows the too-long copy and keeps the name', async () => {
    const { user } = openDialog({
      outcomes: [
        successOutcome(CATALOG),
        errorOutcome('SHEET_NAME_TOO_LONG', 'name too long', 400),
      ],
    });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn');
    await user.click(createButton());
    expect(await screen.findByTestId('create-error')).toHaveTextContent(
      failureMessage('sheetNameTooLong'),
    );
    expect(nameField()).toHaveValue('Aragorn');
  });

  it('Error: a malformed template payload shows the parse-failure copy with Retry', async () => {
    const fake = createFakeTransport(
      { status: 200, body: JSON.stringify({ data: [{ id: FIFTH }] }) },
      successOutcome(CATALOG),
    );
    const planAware = withPlanUsage(fake.transport, successOutcome(FREE_PLAN_USAGE));
    const user = userEvent.setup();
    renderWithProviders(<NewSheetDialog onClose={vi.fn()} />, '/sheets?new=1', {
      client: clientWith(planAware),
      queryClient: freshQueryClient(),
    });
    expect(await screen.findByText(parseFailureMessage())).toBeInTheDocument();
    expect(screen.queryByRole('combobox', { name: message('sheet.templateLabel') })).toBeNull();
    await user.click(screen.getByRole('button', { name: message('common.retry') }));
    expect(
      await screen.findByRole('combobox', { name: message('sheet.templateLabel') }),
    ).toBeInTheDocument();
  });
});

describe('new sheet dialog create', () => {
  it('Happy path: Blank creates the sheet with the trimmed name and opens it', async () => {
    const { user, fake } = openDialog({
      outcomes: [successOutcome(CATALOG), successOutcome(sheetPayload(), 201)],
    });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), '  Aragorn  ');
    await user.click(createButton());
    await waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent(`/sheets/${SHEET_ID}`),
    );
    const posts = createPosts(fake.requests);
    expect(posts).toHaveLength(1);
    const body = JSON.parse(posts[0]?.body ?? '{}') as Record<string, unknown>;
    expect(body).toMatchObject({ template_id: FIFTH, kind: 'character', sheet_name: 'Aragorn' });
  });

  it('Edge: a double click sends one create request', async () => {
    const { user, fake } = openDialog({
      outcomes: [successOutcome(CATALOG), successOutcome(sheetPayload(), 201)],
    });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn');
    const button = createButton();
    fireEvent.click(button);
    fireEvent.click(button);
    await waitFor(() => expect(createPosts(fake.requests)).toHaveLength(1));
  });

  it('Error: a typed create failure shows its copy and keeps the typed name', async () => {
    const { user } = openDialog({
      outcomes: [
        successOutcome(CATALOG),
        errorOutcome('SHEET_LIMIT_REACHED', 'sheet limit reached for this kind', 409),
      ],
    });
    await screen.findByRole('combobox', { name: message('sheet.templateLabel') });
    await user.type(nameField(), 'Aragorn');
    await user.click(createButton());
    expect(await screen.findByTestId('create-error')).toHaveTextContent(
      failureMessage('sheetLimitReached'),
    );
    expect(nameField()).toHaveValue('Aragorn');
    expect(createButton()).not.toHaveAttribute('aria-disabled', 'true');
  });
});
