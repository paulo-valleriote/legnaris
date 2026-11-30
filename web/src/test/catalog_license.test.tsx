import { describe, expect, it } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { Transport } from '../api/transport';
import type { TemplateLicense } from '../api/models/license';
import type { TemplateSummary } from '../api/models/template';
import { LEGAL_PATH, SRD_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import {
  createFakeTransport,
  FREE_PLAN_USAGE,
  successOutcome,
  withPlanUsage,
} from './fake_transport';
import { renderApp } from './render';

const BASE_URL = 'http://api.test';

function entry(overrides: Partial<TemplateSummary> = {}): TemplateSummary {
  return {
    id: 'fifth_character_v1',
    name: '5E Character',
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
    ...overrides,
  };
}

function clientWith(transport: Transport) {
  return createApiClient({ baseUrl: BASE_URL, transport: withPlanUsage(transport) });
}

function detail(license: TemplateLicense | undefined) {
  return {
    id: 'fifth_character_v1',
    name: '5E Character',
    ...(license === undefined ? {} : { license }),
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  };
}

async function openDialog(license: TemplateLicense | undefined) {
  const fake = createFakeTransport(
    successOutcome([entry({ ...(license === undefined ? {} : { license }) })]),
    successOutcome(detail(license)),
  );
  const user = userEvent.setup();
  renderApp('/', {
    client: clientWith(withPlanUsage(fake.transport, successOutcome(FREE_PLAN_USAGE))),
  });
  await user.click(await screen.findByRole('button', { name: /5E Character/ }));
  return { user, fake };
}

describe('catalog license label (LGN-544)', () => {
  it('Happy path: the card shows the CC BY 4.0 label and names the license in its accessible name', async () => {
    const fake = createFakeTransport(successOutcome([entry({ license: 'cc-by-4.0' })]));
    renderApp('/', { client: clientWith(fake.transport) });

    const row = await screen.findByRole('listitem');
    const button = within(row).getByRole('button');

    expect(within(row).getByTestId('license-badge-cc-by-4.0')).toHaveTextContent(
      message('catalog.licenseCcBy'),
    );
    expect(button).toHaveAccessibleName('5E Character, CC BY 4.0, fifth_character_v1');
  });

  it('Happy path: an entry with a game system also names its compatibility', async () => {
    const fake = createFakeTransport(
      successOutcome([
        {
          ...entry({ license: 'cc-by-4.0' }),
          game_system: {
            id: 'fifth',
            name: '5E',
            compatibility_label: '5E compatible',
            notice: { label: 'SRD 5.2.1', path: '/srd' },
          },
        },
      ]),
    );
    renderApp('/', { client: clientWith(fake.transport) });

    const row = await screen.findByRole('listitem');

    expect(within(row).getByRole('button')).toHaveAccessibleName(
      '5E Character, CC BY 4.0, fifth_character_v1, 5E compatible',
    );
  });

  it('Happy path: the id and the compatibility are decorative and the card carries no link', async () => {
    const fake = createFakeTransport(successOutcome([entry({ license: 'cc-by-4.0' })]));
    renderApp('/', { client: clientWith(fake.transport) });

    const row = await screen.findByRole('listitem');
    const [idLine] = within(row).getAllByText('fifth_character_v1');

    expect(idLine).toHaveAttribute('aria-hidden', 'true');
    expect(within(row).queryByRole('link')).toBeNull();
  });

  it('Happy path: Original and ORC carry their own label', async () => {
    const fake = createFakeTransport(
      successOutcome([
        entry({ id: 'original_v1', name: 'Original', license: 'own' }),
        entry({ id: 'horror_v1', name: 'Horror', license: 'orc' }),
      ]),
    );
    renderApp('/', { client: clientWith(fake.transport) });

    await screen.findByTestId('license-badge-own');
    expect(screen.getByTestId('license-badge-own')).toHaveTextContent(
      message('catalog.licenseOwn'),
    );
    expect(screen.getByTestId('license-badge-orc')).toHaveTextContent(
      message('catalog.licenseOrc'),
    );
  });

  it('Edge: a payload without a license draws no label and keeps the plain name', async () => {
    const fake = createFakeTransport(successOutcome([entry()]));
    renderApp('/', { client: clientWith(fake.transport) });

    const row = await screen.findByRole('listitem');

    expect(within(row).queryByTestId(/license-badge/)).toBeNull();
    expect(within(row).getByRole('button')).toHaveAccessibleName(
      '5E Character, fifth_character_v1',
    );
  });

  it('Happy path: the template dialog links CC BY 4.0 to the srd page', async () => {
    await openDialog('cc-by-4.0');

    const line = await screen.findByTestId('detail-license');

    expect(line).toHaveTextContent(message('legal.licenseLabel'));
    expect(within(line).getByTestId('license-badge-cc-by-4.0')).toBeInTheDocument();
    expect(within(line).getByRole('link', { name: message('legal.readLicense') })).toHaveAttribute(
      'href',
      SRD_PATH,
    );
  });

  it('Happy path: the template dialog links ORC and Original to their section on the legal page', async () => {
    await openDialog('orc');
    expect(
      within(await screen.findByTestId('detail-license')).getByRole('link', {
        name: message('legal.readLicense'),
      }),
    ).toHaveAttribute('href', `${LEGAL_PATH}#orc`);
  });

  it('Happy path: the original license links to the original-content note', async () => {
    await openDialog('own');
    expect(
      within(await screen.findByTestId('detail-license')).getByRole('link', {
        name: message('legal.readLicense'),
      }),
    ).toHaveAttribute('href', `${LEGAL_PATH}#original`);
  });
});
