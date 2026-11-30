import { describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { Transport } from '../api/transport';
import { DECLARED_ROUTES, LEGAL_PATH, SRD_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import {
  createDeferredTransport,
  createFakeTransport,
  errorOutcome,
  successOutcome,
} from './fake_transport';
import { renderApp } from './render';

const BASE_URL = 'http://api.test';

const CC_NOTICE = 'Notice text for the CC BY 4.0 section, verbatim from the endpoint.';
const CC_CHANGES = 'Changes text for the CC BY 4.0 section, verbatim from the endpoint.';
const CC_RESERVED = 'Reserved Material for the CC BY 4.0 section.';
const ORC_NOTICE = 'Notice text for the ORC section, verbatim from the endpoint.';
const ORC_ATTRIBUTION = 'Attribution text for the ORC section, verbatim from the endpoint.';
const ORC_RESERVED = 'Reserved Material for the ORC section.';

const LICENSES = [
  {
    id: 'cc-by-4.0',
    title: 'System Reference Document 5.2.1 (CC-BY-4.0)',
    notice: CC_NOTICE,
    changes: CC_CHANGES,
    reserved_material: CC_RESERVED,
  },
  {
    id: 'orc',
    title: 'Basic Roleplaying (ORC)',
    notice: ORC_NOTICE,
    attribution: ORC_ATTRIBUTION,
    reserved_material: ORC_RESERVED,
  },
];

function clientWith(transport: Transport) {
  return createApiClient({ baseUrl: BASE_URL, transport });
}

async function visitWith(transport: Transport) {
  const view = renderApp(LEGAL_PATH, { session: 'unauthenticated', client: clientWith(transport) });
  await waitFor(() => expect(screen.queryByTestId('auth-restoring')).not.toBeInTheDocument());
  return view;
}

describe('legal page (LGN-544)', () => {
  it('Happy path: the legal route is declared public with a deep link', () => {
    const route = DECLARED_ROUTES.find((declared) => declared.path === LEGAL_PATH);

    expect(route).toMatchObject({ audience: 'public', deepLink: true, notFound: false });
  });

  it('Happy path: the heading, the intro and the three anchors are on the page', async () => {
    await visitWith(createFakeTransport(successOutcome(LICENSES)).transport);

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent(
      message('legal.title'),
    );
    expect(screen.getByText(message('legal.intro'))).toBeInTheDocument();

    const toc = screen.getByRole('navigation', { name: message('legal.tocLabel') });
    const anchors = within(toc)
      .getAllByRole('link')
      .map((link) => link.getAttribute('href'));

    expect(anchors).toEqual(['#original', '#cc-by-4-0', '#orc']);
  });

  it('Happy path: every legal text renders verbatim from the endpoint, under its own label', async () => {
    await visitWith(createFakeTransport(successOutcome(LICENSES)).transport);

    const cc = await screen.findByRole('region', {
      name: 'System Reference Document 5.2.1 (CC-BY-4.0)',
    });

    expect(within(cc).getByText(CC_NOTICE)).toBeInTheDocument();
    expect(within(cc).getByText(CC_CHANGES)).toBeInTheDocument();
    expect(within(cc).getByText(CC_RESERVED)).toBeInTheDocument();
    expect(within(cc).getByText(message('legal.changes'))).toBeInTheDocument();
    expect(within(cc).queryByText(message('legal.attribution'))).not.toBeInTheDocument();

    const orc = screen.getByRole('region', { name: 'Basic Roleplaying (ORC)' });

    expect(within(orc).getByText(ORC_NOTICE)).toBeInTheDocument();
    expect(within(orc).getByText(ORC_ATTRIBUTION)).toBeInTheDocument();
    expect(within(orc).getByText(ORC_RESERVED)).toBeInTheDocument();
    expect(within(orc).queryByText(message('legal.changes'))).not.toBeInTheDocument();
    expect(within(orc).queryByText(message('legal.openSrd'))).not.toBeInTheDocument();
  });

  it('Edge: without a changes field the section draws no Changes block and invents no text', async () => {
    const withoutChanges = [
      {
        id: 'cc-by-4.0',
        title: 'System Reference Document 5.2.1 (CC-BY-4.0)',
        notice: CC_NOTICE,
        reserved_material: CC_RESERVED,
      },
    ];

    await visitWith(createFakeTransport(successOutcome(withoutChanges)).transport);

    const cc = await screen.findByRole('region', {
      name: 'System Reference Document 5.2.1 (CC-BY-4.0)',
    });

    expect(within(cc).getByText(CC_NOTICE)).toBeInTheDocument();
    expect(within(cc).queryByText(message('legal.changes'))).not.toBeInTheDocument();
    expect(screen.queryByText(/Legnaris adapts SRD/)).not.toBeInTheDocument();
  });

  it('Happy path: the CC BY section links to the srd page and every section has a back-to-top link', async () => {
    await visitWith(createFakeTransport(successOutcome(LICENSES)).transport);

    const cc = await screen.findByRole('region', {
      name: 'System Reference Document 5.2.1 (CC-BY-4.0)',
    });

    expect(within(cc).getByRole('link', { name: message('legal.openSrd') })).toHaveAttribute(
      'href',
      SRD_PATH,
    );
    expect(within(cc).getByRole('link', { name: message('legal.backToTop') })).toHaveAttribute(
      'href',
      '#top',
    );

    const orc = screen.getByRole('region', { name: 'Basic Roleplaying (ORC)' });
    expect(within(orc).getByRole('link', { name: message('legal.backToTop') })).toBeInTheDocument();
  });

  it('Happy path: the original content note names the maker and links from the table of contents', async () => {
    await visitWith(createFakeTransport(successOutcome(LICENSES)).transport);

    const note = await screen.findByText(message('legal.originalNote'));
    expect(note.closest('#original')).not.toBeNull();
    expect(
      within(note.closest('#original') as HTMLElement).getByText(message('legal.originalTitle')),
    ).toBeInTheDocument();
  });

  it('Edge: while the request is in flight the page shows the loading copy', async () => {
    const deferred = createDeferredTransport();
    await visitWith(deferred.transport);

    expect(screen.getByText(message('legal.loading'))).toBeInTheDocument();
    expect(screen.queryByRole('navigation', { name: message('legal.tocLabel') })).toBeNull();

    deferred.resolve(successOutcome(LICENSES));
  });

  it('Edge: a failure shows the error copy and Try again refetches the notices', async () => {
    const fake = createFakeTransport(
      errorOutcome('INTERNAL', 'boom', 500),
      successOutcome(LICENSES),
    );
    await visitWith(fake.transport);

    expect(await screen.findByText(message('legal.error'))).toBeInTheDocument();

    await userEvent.setup().click(screen.getByRole('button', { name: message('common.retry') }));

    expect(await screen.findByRole('heading', { level: 1 })).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByRole('region', { name: 'Basic Roleplaying (ORC)' })).toBeInTheDocument(),
    );
    expect(fake.attempts).toBe(2);
  });

  it('Edge: an empty list is an error, never a page with hardcoded notices', async () => {
    await visitWith(createFakeTransport(successOutcome([])).transport);

    expect(await screen.findByText(message('legal.error'))).toBeInTheDocument();
    expect(screen.queryByText(/Wizards of the Coast/)).not.toBeInTheDocument();
  });
});
