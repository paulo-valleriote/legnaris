import { describe, expect, it } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { createAuthApi } from '../api/auth_api';
import type { Transport } from '../api/transport';
import { AppProviders } from '../app/providers';
import { DEMO_PATH } from '../app/routes';
import { AuthScreen } from '../auth/auth_screen';
import type { RestoredForm } from '../auth/auth_screen';
import { createAuthSession } from '../auth/auth_session';
import { createMemorySheetStore } from '../library/sheet_store';
import { message } from '../l10n/strings';
import { createDeferredTransport, errorOutcome, successOutcome } from './fake_transport';

const BASE_URL = 'http://api.test';

const SESSION_BODY = { access_token: 'access-1', token_type: 'Bearer', expires_in: 900 };

function renderAuth(
  transport: Transport,
  readCsrfToken: () => string | undefined = () => undefined,
  restore?: RestoredForm,
) {
  const session = createAuthSession({
    authApi: createAuthApi({ baseUrl: BASE_URL, transport, readCsrfToken }),
  });

  const view = render(
    <AppProviders session={session} sheetStore={createMemorySheetStore()}>
      <MemoryRouter>
        <AuthScreen restore={restore} />
      </MemoryRouter>
    </AppProviders>,
  );

  return { session, ...view };
}

describe('auth surface', () => {
  it('Edge: the password is a hidden-content control', () => {
    const deferred = createDeferredTransport();
    renderAuth(deferred.transport);

    expect(screen.getByLabelText(message('auth.passwordLabel'))).toHaveAttribute(
      'type',
      'password',
    );
  });

  it('Edge: a failed submit keeps the typed values and renders the mapped copy', async () => {
    const user = userEvent.setup();
    const fake = createDeferredTransport();
    renderAuth(fake.transport);

    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));

    fake.resolve(errorOutcome('UNAUTHORIZED', 'bad credentials', 401));

    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());
    expect(screen.getByTestId('auth-error')).toHaveTextContent(message('auth.wrongCredentials'));
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveValue('a@b.test');
    expect(screen.getByLabelText(message('auth.passwordLabel'))).toHaveValue('abcdefgh');
  });

  it.each([
    ['Edge: both fields empty', '', '', 'auth.missingCredentials', ['true', 'true']],
    ['Edge: an empty email', '', 'abcdefgh', 'auth.missingEmail', ['true', 'false']],
    ['Edge: an email of spaces only', '   ', 'abcdefgh', 'auth.missingEmail', ['true', 'false']],
    ['Edge: an empty password', 'a@b.test', '', 'auth.missingPassword', ['false', 'true']],
  ] as const)(
    '%s is named and refused before the request',
    async (_name, emailText, passwordText, key, invalid) => {
      const user = userEvent.setup();
      const deferred = createDeferredTransport();
      renderAuth(deferred.transport);
      const email = screen.getByLabelText(message('auth.emailLabel'));
      const password = screen.getByLabelText(message('auth.passwordLabel'));

      if (emailText !== '') {
        await user.type(email, emailText);
      }
      if (passwordText !== '') {
        await user.type(password, passwordText);
      }
      await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));

      expect(screen.getByTestId('auth-error').textContent).toBe(message(key));
      expect(email).toHaveAttribute('aria-invalid', invalid[0]);
      expect(password).toHaveAttribute('aria-invalid', invalid[1]);
      expect(email.getAttribute('aria-describedby')).toBe(
        invalid[0] === 'true' ? 'auth-error' : null,
      );
      expect(password.getAttribute('aria-describedby')).toBe(
        invalid[1] === 'true' ? 'auth-error' : null,
      );
      expect(deferred.attempts).toBe(0);
    },
  );

  it('Happy path: filled credentials clear the empty-field refusal and sign in', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    const { session } = renderAuth(deferred.transport);

    await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));
    deferred.resolve(successOutcome(SESSION_BODY));

    await waitFor(() => expect(session.getSnapshot().state).toBe('authenticated'));
    expect(screen.queryByTestId('auth-error')).not.toBeInTheDocument();
  });

  it('Edge: a duplicate address names the conflict, and any other unmapped registration failure keeps the generic copy', async () => {
    const user = userEvent.setup();
    const duplicate = createDeferredTransport();
    const { unmount } = renderAuth(duplicate.transport);

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.usernameLabel')), 'aragorn');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));
    duplicate.resolve(errorOutcome('CONFLICT', 'email already exists', 409));

    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());
    expect(screen.getByTestId('auth-error').textContent).toBe(message('api.error.conflict'));
    expect(screen.getByTestId('auth-error').textContent).not.toContain('already exists');
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveValue('a@b.test');

    unmount();

    const other = createDeferredTransport();
    renderAuth(other.transport);
    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.usernameLabel')), 'aragorn');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));
    other.resolve(errorOutcome('SOMETHING_NEW', 'email already exists', 409));

    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());
    expect(screen.getByTestId('auth-error').textContent).toBe(message('api.error.unknown'));
  });

  it('Edge: a server message carrying markup never becomes DOM', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    const { container } = renderAuth(deferred.transport);

    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));
    deferred.resolve(errorOutcome('INTERNAL_ERROR', '<script>alert(1)</script>', 500));

    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());
    expect(container.querySelector('script')).toBeNull();
    expect(screen.getByTestId('auth-error')).toHaveTextContent(message('api.error.serverError'));
  });

  it('Edge: switching mode clears a stale error but keeps the typed values', async () => {
    const user = userEvent.setup();
    const fake = createDeferredTransport();
    renderAuth(fake.transport);

    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));
    fake.resolve(errorOutcome('UNAUTHORIZED', 'bad credentials', 401));
    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));

    expect(screen.queryByTestId('auth-error')).not.toBeInTheDocument();
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveValue('a@b.test');
    expect(screen.getByLabelText(message('auth.passwordLabel'))).toHaveValue('abcdefgh');
  });

  it('Edge: an unmapped refusal carries no offered action', async () => {
    const user = userEvent.setup();
    const other = createDeferredTransport();
    renderAuth(other.transport);

    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitLogin') }));
    other.resolve(errorOutcome('SOMETHING_NEW', 'email already exists', 409));

    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());
    expect(screen.getByTestId('auth-error')).toHaveTextContent(message('api.error.unknown'));
    expect(screen.queryByTestId('auth-conflict-action')).not.toBeInTheDocument();
  });

  it('Happy path: the login mode renders email and password, and the register mode adds a username', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    renderAuth(deferred.transport);

    expect(screen.getByLabelText(message('auth.emailLabel'))).toBeInTheDocument();
    expect(screen.getByLabelText(message('auth.passwordLabel'))).toBeInTheDocument();
    expect(screen.queryByLabelText(message('auth.usernameLabel'))).not.toBeInTheDocument();

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));

    expect(screen.getByLabelText(message('auth.usernameLabel'))).toBeInTheDocument();
  });

  it('Happy path: the brand sits in a banner and the form in the only main landmark', () => {
    renderAuth(createDeferredTransport().transport);

    expect(screen.getAllByRole('banner')).toHaveLength(1);
    expect(screen.getAllByRole('main')).toHaveLength(1);
    expect(screen.getByRole('link', { name: message('app.name') })).toBeInTheDocument();
  });

  it('Happy path: the forgot link sits after the password and before the submit', async () => {
    const user = userEvent.setup();
    renderAuth(createDeferredTransport().transport);

    const email = screen.getByLabelText(message('auth.emailLabel'));
    const password = screen.getByLabelText(message('auth.passwordLabel'));
    const reveal = screen.getByRole('button', { name: message('auth.showPassword') });
    const forgot = screen.getByRole('link', { name: message('auth.forgotLink') });
    const submit = screen.getByRole('button', { name: message('auth.submitLogin') });

    expect(email.compareDocumentPosition(password) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(
      password.compareDocumentPosition(forgot) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(forgot.compareDocumentPosition(submit) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();

    email.focus();
    await user.tab();
    expect(password).toHaveFocus();
    await user.tab();
    expect(reveal).toHaveFocus();
    await user.tab();
    expect(forgot).toHaveFocus();
    await user.tab();
    expect(submit).toHaveFocus();

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    expect(screen.queryByRole('link', { name: message('auth.forgotLink') })).toBeNull();
  });

  it('Happy path: the new-account password states the 8 to 72 limit and points at it', async () => {
    const user = userEvent.setup();
    renderAuth(createDeferredTransport().transport);

    expect(screen.getByLabelText(message('auth.passwordLabel'))).not.toHaveAttribute('minLength');
    expect(screen.queryByText(message('auth.passwordLimit'))).not.toBeInTheDocument();

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));

    const password = screen.getByLabelText(message('auth.passwordLabel'));
    expect(password).toHaveAttribute('maxLength', '72');
    expect(password).toHaveAttribute('aria-describedby', 'auth-password-hint');
    expect(screen.getByText(message('auth.passwordLimit'))).toHaveAttribute(
      'id',
      'auth-password-hint',
    );
  });

  it('Error: a multibyte password over 72 bytes is refused before the request', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    renderAuth(deferred.transport);

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.usernameLabel')), 'Aragorn');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), '\u00e1'.repeat(37));
    await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));

    expect(screen.getByTestId('auth-error')).toHaveTextContent(message('auth.passwordTooLong'));
    expect(deferred.attempts).toBe(0);
  });

  it('Error: a password under 8 bytes is refused before the request', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    renderAuth(deferred.transport);

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.usernameLabel')), 'Aragorn');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abc');
    await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));

    expect(screen.getByTestId('auth-error')).toHaveTextContent(message('auth.resetShort'));
    expect(deferred.attempts).toBe(0);
  });

  it('Edge: a refused new account points the password at the hint and the error together', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    renderAuth(deferred.transport);

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.usernameLabel')), 'Aragorn');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'short');
    await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));
    deferred.resolve(errorOutcome('INVALID_REQUEST', 'invalid', 400));

    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());
    expect(screen.getByLabelText(message('auth.passwordLabel'))).toHaveAttribute(
      'aria-describedby',
      'auth-password-hint auth-error',
    );
  });

  it('Happy path: the heading and supporting line follow the selected mode', async () => {
    const user = userEvent.setup();
    renderAuth(createDeferredTransport().transport);

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(message('auth.titleLogin'));
    expect(screen.getByText(message('auth.subtitleLogin'))).toBeInTheDocument();

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
      message('auth.titleRegister'),
    );
    expect(screen.queryByText(message('auth.subtitleLogin'))).not.toBeInTheDocument();
    expect(screen.getByText(message('auth.subtitleRegister'))).toBeInTheDocument();
  });

  it('Happy path: the new-account mode offers the live sheet before any account', async () => {
    const user = userEvent.setup();
    renderAuth(createDeferredTransport().transport);

    expect(screen.queryByRole('link', { name: message('auth.tryFirst') })).not.toBeInTheDocument();
    expect(screen.queryByText(message('auth.reassurance'))).not.toBeInTheDocument();

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));

    expect(screen.getByText(message('auth.reassurance'))).toBeInTheDocument();
    expect(screen.getByRole('link', { name: message('auth.tryFirst') })).toHaveAttribute(
      'href',
      DEMO_PATH,
    );
  });

  it('Edge: a sheet link being opened gets no detour to the demo', () => {
    const session = createAuthSession({
      authApi: createAuthApi({
        baseUrl: BASE_URL,
        transport: createDeferredTransport().transport,
        readCsrfToken: () => undefined,
      }),
    });
    render(
      <AppProviders session={session} sheetStore={createMemorySheetStore()}>
        <MemoryRouter>
          <AuthScreen initialMode="register" next="/sheets/0190f7a4-0000-7000-8000-000000000000" />
        </MemoryRouter>
      </AppProviders>,
    );

    expect(screen.queryByRole('link', { name: message('auth.tryFirst') })).not.toBeInTheDocument();
  });

  it('Happy path: the mode switch names its group and marks exactly one mode as selected', () => {
    renderAuth(createDeferredTransport().transport);

    expect(
      screen.getByRole('tablist', { name: message('auth.modeGroupLabel') }),
    ).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: message('auth.modeLogin') })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    expect(screen.getByRole('tab', { name: message('auth.modeRegister') })).toHaveAttribute(
      'aria-selected',
      'false',
    );
  });

  it('Happy path: the primary action disables and shows progress while a submit is in flight, and a repeat activation issues no second request', async () => {
    const user = userEvent.setup();
    const deferred = createDeferredTransport();
    renderAuth(deferred.transport);

    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');

    const submit = screen.getByRole('button', { name: message('auth.submitLogin') });
    await user.click(submit);

    expect(submit).toBeDisabled();
    expect(submit).toHaveAttribute('aria-busy', 'true');

    await user.click(submit);
    expect(deferred.attempts).toBe(1);

    deferred.resolve(successOutcome(SESSION_BODY));
  });

  it('Happy path: a form that comes back from an abandoned step keeps the address and the mode, and the password is empty', () => {
    renderAuth(createDeferredTransport().transport, () => undefined, {
      origin: 'register',
      email: 'a@b.test',
      username: 'aragorn',
    });

    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveValue('a@b.test');
    expect(screen.getByLabelText(message('auth.usernameLabel'))).toHaveValue('aragorn');
    expect(screen.getByLabelText(message('auth.passwordLabel'))).toHaveValue('');
    expect(screen.getByRole('tab', { name: message('auth.modeRegister') })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveFocus();
  });

  it('Happy path: the duplicate-address refusal offers the sign-in it promises, keeping the typed values', async () => {
    const user = userEvent.setup();
    const duplicate = createDeferredTransport();
    renderAuth(duplicate.transport);

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.usernameLabel')), 'aragorn');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));
    duplicate.resolve(errorOutcome('CONFLICT', 'email already exists', 409));

    await waitFor(() => expect(screen.getByTestId('auth-error')).toBeInTheDocument());
    expect(screen.getByTestId('auth-error')).toHaveTextContent(message('api.error.conflict'));
    expect(screen.getByTestId('auth-conflict-action')).toBeInTheDocument();
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveValue('a@b.test');
  });

  it('Happy path: taking the offered action switches to sign-in, keeps the address and moves the focus to the password', async () => {
    const user = userEvent.setup();
    const duplicate = createDeferredTransport();
    renderAuth(duplicate.transport);

    await user.click(screen.getByRole('tab', { name: message('auth.modeRegister') }));
    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.type(screen.getByLabelText(message('auth.passwordLabel')), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: message('auth.submitRegister') }));
    duplicate.resolve(errorOutcome('CONFLICT', 'email already exists', 409));

    await waitFor(() => expect(screen.getByTestId('auth-conflict-action')).toBeInTheDocument());
    await user.click(screen.getByTestId('auth-conflict-action'));

    expect(screen.getByRole('tab', { name: message('auth.modeLogin') })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    expect(screen.queryByLabelText(message('auth.usernameLabel'))).not.toBeInTheDocument();
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveValue('a@b.test');
    expect(screen.getByLabelText(message('auth.passwordLabel'))).toHaveValue('abcdefgh');
    expect(screen.getByLabelText(message('auth.passwordLabel'))).toHaveFocus();
    expect(screen.queryByTestId('auth-error')).not.toBeInTheDocument();
  });
});
