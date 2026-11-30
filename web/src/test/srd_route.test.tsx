import { describe, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import type { Transport } from '../api/transport';
import { createApiClient } from '../api/client';
import { DECLARED_ROUTES, LEGAL_PATH, SRD_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import { createFakeTransport, errorOutcome, successOutcome } from './fake_transport';
import { renderApp } from './render';

vi.setConfig({ testTimeout: 15_000 });

const NOTICE =
  'This work includes material from the System Reference Document 5.2.1 (“SRD 5.2.1”) by Wizards of the Coast LLC, available at https://www.dndbeyond.com/srd. The SRD 5.2.1 is licensed under the Creative Commons Attribution 4.0 International License, available at https://creativecommons.org/licenses/by/4.0/legalcode.';

const CHANGES =
  "Legnaris adapts SRD 5.2.1 rules into sheet fields, formulas and labels; rule text is shortened and the name of the publisher's game is removed.";

const LICENSES = [
  {
    id: 'cc-by-4.0',
    title: 'System Reference Document 5.2.1 (CC-BY-4.0)',
    notice: NOTICE,
    changes: CHANGES,
    reserved_material:
      'The Legnaris name, logo, interface, original template text and artwork are Reserved Material.',
  },
  {
    id: 'orc',
    title: 'Basic Roleplaying (ORC)',
    notice: 'ORC notice.',
    attribution: 'ORC attribution.',
    reserved_material: 'ORC reserved material.',
  },
];

function clientWith(transport: Transport) {
  return createApiClient({ baseUrl: 'http://api.test', transport });
}

async function visit(path: string, transport?: Transport) {
  const view = renderApp(path, {
    session: 'unauthenticated',
    ...(transport === undefined ? {} : { client: clientWith(transport) }),
  });
  await waitFor(() => expect(screen.queryByTestId('auth-restoring')).not.toBeInTheDocument());
  return view;
}

describe('srd route (LGN-420)', () => {
  it('Happy path: the srd route is declared public with a deep link', () => {
    const route = DECLARED_ROUTES.find((declared) => declared.path === SRD_PATH);

    expect(route).toMatchObject({ audience: 'public', deepLink: true, notFound: false });
  });

  it('Happy path: a visitor without a session reads both texts verbatim from the license endpoint', async () => {
    const view = await visit(SRD_PATH, createFakeTransport(successOutcome(LICENSES)).transport);

    const notice = await screen.findByText(NOTICE);
    const changes = screen.getByText(CHANGES);

    expect(notice.textContent).toBe(NOTICE);
    expect(changes.textContent).toBe(CHANGES);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(message('srd.title'));
    expect(screen.queryByRole('navigation', { name: 'Primary' })).not.toBeInTheDocument();

    view.unmount();
  });

  it('Edge: the page carries only the two licence paragraphs, the all-licenses link and no disclaimer', async () => {
    await visit(SRD_PATH, createFakeTransport(successOutcome(LICENSES)).transport);

    const paragraphs = await screen.findAllByRole('paragraph');
    expect(paragraphs).toHaveLength(3);
    expect(screen.getByRole('link', { name: message('legal.allLicenses') })).toHaveAttribute(
      'href',
      LEGAL_PATH,
    );
    expect(screen.queryByText(/not affiliated/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/trademark/i)).not.toBeInTheDocument();
  });

  it('Edge: when the endpoint fails the page shows the error copy instead of a hardcoded text', async () => {
    await visit(SRD_PATH, createFakeTransport(errorOutcome('INTERNAL', 'boom', 500)).transport);

    expect(await screen.findByText(message('legal.error'))).toBeInTheDocument();
    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
  });

  it('Edge: the landing, the demo and the legal page link to the public licence surfaces', async () => {
    for (const path of ['/', '/demo']) {
      const view = await visit(path);
      await screen.findByRole('heading', { level: 1 }, { timeout: 5000 });
      const footer = screen.getByRole('contentinfo');
      expect(footer.querySelector(`a[href="${SRD_PATH}"]`)).not.toBeNull();
      expect(footer.querySelector(`a[href="${LEGAL_PATH}"]`)).not.toBeNull();
      view.unmount();
    }

    const legal = await visit(LEGAL_PATH, createFakeTransport(successOutcome(LICENSES)).transport);
    expect(await screen.findByRole('link', { name: message('legal.openSrd') })).toHaveAttribute(
      'href',
      SRD_PATH,
    );
    legal.unmount();

    const privacy = await visit('/privacy');
    await screen.findByRole('heading', { level: 1 });
    const hrefs = screen.getAllByRole('link').map((link) => link.getAttribute('href') ?? '');
    for (const href of hrefs) {
      expect(new URL(href, 'http://legnaris.test').pathname).not.toBe(SRD_PATH);
      expect(new URL(href, 'http://legnaris.test').pathname).not.toBe(LEGAL_PATH);
    }
    privacy.unmount();
  });
});
