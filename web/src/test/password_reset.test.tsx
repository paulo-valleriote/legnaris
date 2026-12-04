import { describe, expect, it } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { createAuthApi } from '../api/auth_api';
import { AppProviders } from '../app/providers';
import { createAuthSession } from '../auth/auth_session';
import { ForgotPasswordScreen } from '../auth/forgot_password_screen';
import { ResetPasswordScreen } from '../auth/reset_password_screen';
import { createMemorySheetStore } from '../library/sheet_store';
import { message, messageWith } from '../l10n/strings';
import { createFakeTransport, errorOutcome, successOutcome } from './fake_transport';
import type { FakeOutcome } from './fake_transport';

const BASE_URL = 'http://api.test';
const SESSION = { access_token: 'access-1', token_type: 'Bearer', expires_in: 900 };

function setup(path: string, outcomes: FakeOutcome[]) {
  const fake = createFakeTransport(...outcomes);
  const session = createAuthSession({
    authApi: createAuthApi({
      baseUrl: BASE_URL,
      transport: fake.transport,
      readCsrfToken: () => 'csrf-token',
    }),
  });
  const view = render(
    <MemoryRouter initialEntries={[path]}>
      <AppProviders session={session} sheetStore={createMemorySheetStore()}>
        <Routes>
          <Route path="/forgot-password" element={<ForgotPasswordScreen />} />
          <Route path="/reset-password" element={<ResetPasswordScreen />} />
          <Route path="/sign-in" element={<p>sign in</p>} />
        </Routes>
      </AppProviders>
    </MemoryRouter>,
  );
  return { fake, session, ...view };
}

describe('the password reset request (LGN-445)', () => {
  it('Happy path: asking for a link always shows the generic sent state', async () => {
    const user = userEvent.setup();
    const { fake } = setup('/forgot-password', [successOutcome(undefined, 202)]);

    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.click(screen.getByRole('button', { name: message('auth.forgotSubmit') }));

    expect(await screen.findByText(message('auth.codeTitleLogin'))).toBeInTheDocument();
    expect(
      screen.getByText(messageWith('auth.forgotSentBodyEmail', { email: 'a@b.test' })),
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: message('auth.forgotEnterCode') })).toHaveAttribute(
      'href',
      '/reset-password?email=a%40b.test',
    );
    expect(screen.getByRole('button', { name: message('auth.forgotAnother') })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: message('auth.codeTitleLogin') })).toHaveFocus();
    expect(screen.getByRole('link', { name: message('auth.codeBackLogin') })).toHaveAttribute(
      'href',
      '/sign-in',
    );
    expect(fake.lastRequest?.method).toBe('POST');
    expect(fake.lastRequest?.url).toBe('http://api.test/v1/auth/password/forgot');
    expect(JSON.parse(fake.lastRequest?.body ?? '')).toEqual({ email: 'a@b.test' });
  });

  it('Edge: a rate-limited request explains the wait', async () => {
    const user = userEvent.setup();
    setup('/forgot-password', [errorOutcome('RATE_LIMITED', 'slow down', 429)]);

    await user.type(screen.getByLabelText(message('auth.emailLabel')), 'a@b.test');
    await user.click(screen.getByRole('button', { name: message('auth.forgotSubmit') }));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent(message('auth.forgotRateLimitedNotice'));
    expect(alert).toHaveClass('lg-visually-hidden');
    expect(screen.getByText(/Try again in/)).toHaveAttribute('aria-hidden', 'true');
    expect(screen.queryByText(message('auth.codeTitleLogin'))).not.toBeInTheDocument();
  });
});

describe('the new password screen (LGN-445)', () => {
  it('Edge: the email from the previous step is prefilled and the code has focus', () => {
    setup('/reset-password?email=a%40b.test', [successOutcome(undefined)]);
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveValue('a@b.test');
    expect(screen.getByLabelText(message('auth.codeLabel'))).toHaveFocus();
  });

  it('Edge: without a prefilled email the email field takes focus', () => {
    setup('/reset-password', [successOutcome(undefined)]);
    expect(screen.getByLabelText(message('auth.emailLabel'))).toHaveFocus();
  });

  it('Edge: a short password or a mismatch is refused before the API', async () => {
    const user = userEvent.setup();
    const { fake } = setup('/reset-password?email=a%40b.test', [successOutcome(undefined)]);

    const code = screen.getByLabelText(message('auth.codeLabel'));
    const password = screen.getByLabelText(message('auth.resetPasswordLabel'));
    const confirmation = screen.getByLabelText(message('auth.resetConfirmLabel'));

    await user.type(code, '123456');
    await user.type(password, 'short');
    await user.type(confirmation, 'short');
    await user.click(screen.getByRole('button', { name: message('auth.resetSubmit') }));
    expect(screen.getByRole('alert')).toHaveTextContent(message('auth.resetShort'));

    await user.clear(password);
    await user.type(password, 'long enough');
    await user.click(screen.getByRole('button', { name: message('auth.resetSubmit') }));
    expect(screen.getByRole('alert')).toHaveTextContent(message('auth.resetMismatch'));

    expect(fake.requests).toHaveLength(0);
  });

  it('Edge: an invalid or expired code keeps the user on the form', async () => {
    const user = userEvent.setup();
    setup('/reset-password?email=a%40b.test', [errorOutcome('OTP_INVALID', 'invalid code', 401)]);

    await user.type(screen.getByLabelText(message('auth.codeLabel')), '123456');
    await user.type(screen.getByLabelText(message('auth.resetPasswordLabel')), 'long enough');
    await user.type(screen.getByLabelText(message('auth.resetConfirmLabel')), 'long enough');
    await user.click(screen.getByRole('button', { name: message('auth.resetSubmit') }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message('auth.resetExpiredCode'));
    expect(screen.getByRole('button', { name: message('auth.resetSubmit') })).toBeEnabled();
  });

  it('Happy path: resending starts a 60 s cooldown without blocking the submit', async () => {
    const user = userEvent.setup();
    const { fake, session } = setup('/reset-password?email=a%40b.test', [
      successOutcome(undefined, 202),
      successOutcome(SESSION),
    ]);

    await user.click(screen.getByRole('button', { name: message('auth.codeResend') }));

    await waitFor(() =>
      expect(
        fake.requests.filter((request) => request.url.endsWith('/auth/password/forgot')),
      ).toHaveLength(1),
    );
    const cooldown = await screen.findByRole('button', {
      name: messageWith('auth.codeResendIn', { seconds: 60 }),
    });
    expect(cooldown).toBeDisabled();
    const submit = screen.getByRole('button', { name: message('auth.resetSubmit') });
    expect(submit).toBeEnabled();

    await user.type(screen.getByLabelText(message('auth.codeLabel')), '123456');
    await user.type(screen.getByLabelText(message('auth.resetPasswordLabel')), 'long enough');
    await user.type(screen.getByLabelText(message('auth.resetConfirmLabel')), 'long enough');
    await user.click(submit);

    await waitFor(() => expect(session.getSnapshot().state).toBe('authenticated'));
  });

  it('Happy path: a valid code sets the password and enters the session', async () => {
    const user = userEvent.setup();
    const { fake, session } = setup('/reset-password?email=a%40b.test', [successOutcome(SESSION)]);

    await user.type(screen.getByLabelText(message('auth.codeLabel')), '123456');
    await user.type(screen.getByLabelText(message('auth.resetPasswordLabel')), 'long enough');
    await user.type(screen.getByLabelText(message('auth.resetConfirmLabel')), 'long enough');
    await user.click(screen.getByRole('button', { name: message('auth.resetSubmit') }));

    await waitFor(() => expect(session.getSnapshot().state).toBe('authenticated'));
    expect(session.getSnapshot().accessToken).toBe('access-1');
    expect(session.getSnapshot().notice).toBe('passwordReset');
    expect(JSON.parse(fake.lastRequest?.body ?? '')).toEqual({
      email: 'a@b.test',
      code: '123456',
      new_password: 'long enough',
    });
  });

  it('Happy path: the password field states the 8 to 72 limit before any error', async () => {
    setup('/reset-password?email=a%40b.test', [successOutcome(undefined)]);
    const password = screen.getByLabelText(message('auth.resetPasswordLabel'));
    const hint = screen.getByText(message('auth.passwordLimit'));

    expect(hint).toHaveAttribute('id', 'reset-password-hint');
    expect(password).toHaveAttribute('maxLength', '72');
    expect(password).toHaveAttribute('aria-describedby', 'reset-password-hint');
  });

  it('Error: a multibyte password over 72 bytes is refused before the request', async () => {
    const user = userEvent.setup();
    const { fake } = setup('/reset-password?email=a%40b.test', [successOutcome(undefined)]);

    await user.type(screen.getByLabelText(message('auth.codeLabel')), '123456');
    await user.type(screen.getByLabelText(message('auth.resetPasswordLabel')), '\u00e1'.repeat(37));
    await user.type(screen.getByLabelText(message('auth.resetConfirmLabel')), '\u00e1'.repeat(37));
    await user.click(screen.getByRole('button', { name: message('auth.resetSubmit') }));

    expect(screen.getByRole('alert')).toHaveTextContent(message('auth.passwordTooLong'));
    expect(fake.attempts).toBe(0);
  });

  it('Edge: a failed code points the password at the hint and the error together', async () => {
    const user = userEvent.setup();
    setup('/reset-password?email=a%40b.test', [errorOutcome('OTP_INVALID', 'invalid', 401)]);

    await user.type(screen.getByLabelText(message('auth.codeLabel')), '123456');
    await user.type(screen.getByLabelText(message('auth.resetPasswordLabel')), 'long enough');
    await user.type(screen.getByLabelText(message('auth.resetConfirmLabel')), 'long enough');
    await user.click(screen.getByRole('button', { name: message('auth.resetSubmit') }));

    await screen.findByRole('alert');
    expect(screen.getByLabelText(message('auth.resetPasswordLabel'))).toHaveAttribute(
      'aria-describedby',
      'reset-password-hint reset-error',
    );
  });
});
