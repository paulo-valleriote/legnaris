import { describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { UserEvent } from '@testing-library/user-event';
import { QueryClient } from '@tanstack/react-query';
import { createAuthApi, type AuthApi } from '../api/auth_api';
import { createApiClient } from '../api/client';
import type { HttpRequest, Transport } from '../api/transport';
import { createAuthSession } from '../auth/auth_session';
import { message } from '../l10n/strings';
import {
  createDeferredTransport,
  createFakeTransport,
  errorOutcome,
  successOutcome,
  withPlanUsage,
} from './fake_transport';
import { renderApp } from './render';

const BASE_URL = 'http://api.test';
const SESSION_BODY = { access_token: 'access-1', token_type: 'Bearer', expires_in: 900 };

function authApiWith(transport: Transport): AuthApi {
  return createAuthApi({ baseUrl: BASE_URL, transport, readCsrfToken: () => 'csrf-token' });
}

function restoringSession(transport: Transport) {
  return createAuthSession({ authApi: authApiWith(transport) });
}

function clientWith(transport: Transport) {
  return createApiClient({ baseUrl: BASE_URL, transport });
}

function appQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } });
}

function postRequests(requests: readonly HttpRequest[]): HttpRequest[] {
  return requests.filter((request) => request.method === 'POST' && request.url.endsWith('/sheets'));
}

async function submitRegister(user: UserEvent) {
  await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
  await user.type(screen.getByLabelText(message('auth.usernameLabel')), 'aragorn');
  await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
  await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));
}

async function submitLogin(user: UserEvent) {
  await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
  await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
  await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));
}

function newSheetDialog() {
  return screen.queryByRole('dialog', { name: message('sheet.dialogTitle') });
}

async function registerAt(path: string, auth: ReturnType<typeof createDeferredTransport>) {
  const user = userEvent.setup();
  const session = restoringSession(auth.transport);
  const client = createFakeTransport(successOutcome([]), successOutcome([]));

  renderApp(path, {
    session,
    client: clientWith(withPlanUsage(client.transport)),
    queryClient: appQueryClient(),
  });

  auth.resolve(errorOutcome('UNAUTHORIZED', 'no cookie', 401));
  await screen.findByLabelText(message('auth.emailLabel'));
  await submitRegister(user);

  await waitFor(() => expect(auth.attempts).toBe(2));
  auth.resolve(successOutcome(SESSION_BODY));

  return { user, client };
}

describe('a sign-up started on the home page', () => {
  it('Happy path: the fifth intent lands on Sheets with the New sheet modal open and creates nothing', async () => {
    const auth = createDeferredTransport();
    const { client } = await registerAt('/sign-up?start=fifth', auth);

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expect(await screen.findByRole('dialog', { name: message('sheet.dialogTitle') })).toBeVisible();
    expect(screen.getByTestId('location-pathname')).toHaveTextContent('/sheets');
    expect(screen.getByTestId('location-query')).toHaveTextContent('?new=1');
    expect(postRequests(client.requests)).toHaveLength(0);
  });

  it('Happy path: the fantasy alias lands on the same modal and creates nothing', async () => {
    const auth = createDeferredTransport();
    const { client } = await registerAt('/sign-up?start=fantasy', auth);

    expect(await screen.findByRole('dialog', { name: message('sheet.dialogTitle') })).toBeVisible();
    expect(postRequests(client.requests)).toHaveLength(0);
  });

  it('Happy path: the start intent is replaced by the modal parameter, so a reload does not reopen the sign-up path', async () => {
    const auth = createDeferredTransport();
    await registerAt('/sign-up?start=fifth', auth);

    await screen.findByRole('dialog', { name: message('sheet.dialogTitle') });
    expect(screen.getByTestId('location-query')).not.toHaveTextContent('start=');
  });

  it('Happy path: the intent survives the email code step and opens the modal after verification', async () => {
    const user = userEvent.setup();
    const auth = createDeferredTransport();
    const session = restoringSession(auth.transport);
    const client = createFakeTransport(successOutcome([]), successOutcome([]));

    renderApp('/sign-up?start=fifth', {
      session,
      client: clientWith(withPlanUsage(client.transport)),
      queryClient: appQueryClient(),
    });

    auth.resolve(errorOutcome('UNAUTHORIZED', 'no cookie', 401));
    await screen.findByLabelText(message('auth.emailLabel'));
    await submitRegister(user);

    await waitFor(() => expect(auth.attempts).toBe(2));
    auth.resolve(
      successOutcome({ challenge_id: 'challenge-1', expires_in: 600, resend_after: 60 }, 202),
    );

    const code = await screen.findByLabelText(message('auth.codeLabel'));
    await user.click(code);
    await user.paste('042917');
    await user.click(screen.getByRole('button', { name: message('auth.codeSubmit') }));

    await waitFor(() => expect(auth.attempts).toBe(3));
    auth.resolve(successOutcome(SESSION_BODY));

    expect(await screen.findByRole('dialog', { name: message('sheet.dialogTitle') })).toBeVisible();
    expect(postRequests(client.requests)).toHaveLength(0);
  });

  it('Edge: an explicit next path wins over the start intent and opens no modal', async () => {
    const auth = createDeferredTransport();
    const { client } = await registerAt('/sign-up?start=fifth&next=%2Fplans', auth);

    await waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent('/plans'),
    );
    expect(newSheetDialog()).not.toBeInTheDocument();
    expect(postRequests(client.requests)).toHaveLength(0);
  });

  it('Edge: an unknown intent lands on Sheets with no modal and creates no sheet', async () => {
    const auth = createDeferredTransport();
    const { client } = await registerAt('/sign-up?start=druid', auth);

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expect(screen.getByTestId('location-query')).toBeEmptyDOMElement();
    expect(newSheetDialog()).not.toBeInTheDocument();
    expect(postRequests(client.requests)).toHaveLength(0);
  });

  it('Edge: the intent on a sign-in path is ignored and creates no sheet', async () => {
    const auth = createDeferredTransport();
    const session = restoringSession(auth.transport);
    const client = createFakeTransport(successOutcome([]));
    const user = userEvent.setup();

    renderApp('/sign-in?start=fifth', {
      session,
      client: clientWith(withPlanUsage(client.transport)),
      queryClient: appQueryClient(),
    });

    auth.resolve(errorOutcome('UNAUTHORIZED', 'no cookie', 401));
    await screen.findByLabelText(message('auth.emailLabel'));
    await submitLogin(user);

    await waitFor(() => expect(auth.attempts).toBe(2));
    auth.resolve(successOutcome(SESSION_BODY));

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expect(newSheetDialog()).not.toBeInTheDocument();
    expect(postRequests(client.requests)).toHaveLength(0);
  });
});
