import { beforeEach, describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { onlineManager } from '@tanstack/react-query';
import { createApiClient } from '../api/client';
import { browserName } from '../feedback/browser_name';
import { message } from '../l10n/strings';
import { forgetOriginPage, routeOf } from '../shell/origin_page';
import {
  createDeferredTransport,
  createFakeTransport,
  errorOutcome,
  type FakeOutcome,
} from './fake_transport';
import { renderApp } from './render';

const SENT = { status: 204, body: '' };

function open(...outcomes: FakeOutcome[]) {
  const fake = createFakeTransport(...outcomes);
  renderApp('/feedback', {
    client: createApiClient({ baseUrl: 'http://api.test', transport: fake.transport }),
  });
  return fake;
}

const box = () => screen.getByRole('textbox', { name: message('feedback.messageLabel') });
const send = () => screen.getByRole('button', { name: message('feedback.send') });

describe('feedback screen (LGN-762)', () => {
  beforeEach(() => forgetOriginPage());

  it('Happy path: sends the chosen type and text, confirms and clears the form', async () => {
    const user = userEvent.setup();
    const fake = open(SENT);

    await user.click(screen.getByText(message('feedback.idea')));
    expect(screen.getByRole('heading', { name: message('feedback.ideaPrompt') })).toBeVisible();
    await user.type(box(), 'Dark dice');
    await user.click(send());

    expect(await screen.findByText(message('feedback.sent'))).toBeVisible();
    expect(box()).toHaveValue('');
    expect(fake.lastRequest?.url).toBe('http://api.test/v1/feedback');
    expect(JSON.parse(fake.lastRequest?.body ?? '{}')).toEqual({
      category: 'idea',
      message: 'Dark dice',
      page: '',
      app_version: __APP_BUILD__,
    });
  });

  it('Error: keeps the text when the send fails, and hides the failure on the next edit', async () => {
    const user = userEvent.setup();
    open(errorOutcome('RATE_LIMITED', 'too much feedback', 429));

    await user.type(box(), 'Broken');
    await user.click(send());

    expect(await screen.findByText(/Your text is still here/)).toBeVisible();
    expect(box()).toHaveValue('Broken');
    await user.type(box(), '!');
    expect(screen.queryByText(/Your text is still here/)).not.toBeInTheDocument();
  });

  it('Error: an offline send fails at once and keeps the text', async () => {
    const user = userEvent.setup();
    onlineManager.setOnline(false);
    try {
      open({ failure: new TypeError('offline') });
      await user.type(box(), 'Broken');
      await user.click(send());

      expect(await screen.findByText(/Your text is still here/)).toBeVisible();
      expect(box()).toHaveValue('Broken');
    } finally {
      onlineManager.setOnline(true);
    }
  });

  it('Edge: the text cannot change while a send is in flight', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    renderApp('/feedback', {
      client: createApiClient({ baseUrl: 'http://api.test', transport: deferred.transport }),
    });

    await user.type(box(), 'Broken');
    await user.click(send());
    await user.type(box(), ' more');

    expect(box()).toHaveValue('Broken');
    deferred.resolve(SENT);
    expect(await screen.findByText(message('feedback.sent'))).toBeVisible();
  });

  it('Edge: blank text cannot be sent and the field stops at the limit', async () => {
    const user = userEvent.setup();
    const fake = open(SENT);

    expect(send()).toBeDisabled();
    await user.type(box(), '   ');
    expect(send()).toBeDisabled();
    expect(box()).toHaveAttribute('maxlength', '2000');
    expect(fake.attempts).toBe(0);
  });

  it('Happy path: the user menu opens the page and reports the screen it came from', async () => {
    const user = userEvent.setup();
    renderApp('/plans');

    await user.click(screen.getByRole('button', { name: /tester|Account/ }));
    await user.click(screen.getByRole('link', { name: message('nav.feedback') }));

    expect(screen.getByText('Page /plans')).toBeVisible();
  });
});

describe('what feedback tells about the player', () => {
  it('Edge: ids and invite codes never leave as part of the page', () => {
    expect(routeOf('/sheets/0190b2f4-1111-7000-8000-000000000001')).toBe('/sheets/:id');
    expect(routeOf('/join/SECRET')).toBe('/join/:code');
    expect(routeOf('/sheets')).toBe('/sheets');
  });

  it('Happy path: names the browser and system, and says nothing for an unknown agent', () => {
    expect(browserName('Mozilla/5.0 (Linux; Android 14) Chrome/120 Safari/537')).toBe(
      'Chrome · Android',
    );
    expect(browserName('Mozilla/5.0 (Windows NT 10.0) Edg/120')).toBe('Edge · Windows');
    expect(browserName('curl/8')).toBe('');
  });
});
