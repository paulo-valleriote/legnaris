import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { failureCopy, failureKind } from '../api/error_mapper';
import { useAuthSession } from '../app/providers';
import { SIGN_IN_PATH } from '../app/routes';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { AuthStage } from './auth_stage';
import { passwordProblem } from './password';
import './auth.css';

const CODE_LENGTH = 6;
const MAX_PASSWORD = 72;
const RESEND_COOLDOWN = 60;

function normaliseCode(raw: string): string {
  return raw.replace(/\D/g, '').slice(0, CODE_LENGTH);
}

function retrySeconds(cause: unknown): number {
  const value = (cause as { retryAfterMs?: number }).retryAfterMs;
  return Number.isFinite(value) ? Math.max(1, Math.ceil((value as number) / 1000)) : 1;
}

export function ResetPasswordScreen() {
  const session = useAuthSession();
  const [params] = useSearchParams();
  const [email, setEmail] = useState(params.get('email') ?? '');
  const [code, setCode] = useState('');
  const [password, setPassword] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [resending, setResending] = useState(false);
  const [wait, setWait] = useState(0);
  const [error, setError] = useState<string | undefined>(undefined);
  const [notice, setNotice] = useState<string | undefined>(undefined);
  const fieldRef = useRef<HTMLInputElement>(null);
  const codeRef = useRef<HTMLInputElement>(null);
  const mounted = useRef(false);

  useEffect(() => {
    if (mounted.current) {
      return;
    }
    mounted.current = true;
    (email === '' ? fieldRef.current : codeRef.current)?.focus();
  }, [email]);

  useEffect(() => {
    if (wait <= 0) {
      return undefined;
    }
    const timer = window.setInterval(() => setWait((value) => Math.max(0, value - 1)), 1000);
    return () => window.clearInterval(timer);
  }, [wait]);

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (submitting) {
      return;
    }
    if (code.length !== CODE_LENGTH) {
      setError(message('auth.resetCodeFormat'));
      return;
    }
    const problem = passwordProblem(password);

    if (problem === 'short') {
      setError(message('auth.resetShort'));
      return;
    }

    if (problem === 'long') {
      setError(message('auth.passwordTooLong'));
      return;
    }
    if (password !== confirmation) {
      setError(message('auth.resetMismatch'));
      return;
    }
    setError(undefined);
    setNotice(undefined);
    setSubmitting(true);
    void session
      .resetPassword({ email: email.trim(), code, newPassword: password })
      .catch((cause: unknown) => {
        if (failureKind(cause) === 'invalidCode') {
          setError(message('auth.resetExpiredCode'));
        } else {
          setError(failureCopy(cause));
        }
      })
      .finally(() => setSubmitting(false));
  };

  const resend = () => {
    if (resending || wait > 0 || email.trim() === '') {
      return;
    }
    setResending(true);
    setError(undefined);
    void session
      .requestPasswordReset(email.trim())
      .then(() => {
        setWait(RESEND_COOLDOWN);
        setNotice(message('auth.codeResendSent'));
      })
      .catch((cause: unknown) => {
        if (failureKind(cause) === 'rateLimited') {
          const seconds = retrySeconds(cause);
          setWait(seconds);
          setError(messageWith('auth.forgotRateLimited', { seconds }));
        } else {
          setError(failureCopy(cause));
        }
      })
      .finally(() => setResending(false));
  };

  return (
    <div className="lg-auth">
      <AuthStage />
      <main className="lg-auth__panel" aria-labelledby="reset-title">
        <div className="lg-auth__intro">
          <h1 className="lg-auth__title" id="reset-title">
            {message('auth.resetTitle')}
          </h1>
          <p className="lg-auth__subtitle">{message('auth.resetSubtitle')}</p>
        </div>
        <form className="lg-auth__form" onSubmit={submit}>
          <div className="lg-auth__field">
            <label className="lg-auth__label" htmlFor="reset-email">
              {message('auth.emailLabel')}
            </label>
            <input
              id="reset-email"
              ref={fieldRef}
              className="lg-auth__input"
              type="email"
              autoComplete="email"
              required
              value={email}
              onChange={(event) => setEmail(event.target.value)}
            />
          </div>
          <div className="lg-auth__field">
            <label className="lg-auth__label" htmlFor="reset-code">
              {message('auth.codeLabel')}
            </label>
            <input
              id="reset-code"
              ref={codeRef}
              className="lg-auth__input"
              type="text"
              inputMode="numeric"
              autoComplete="one-time-code"
              maxLength={CODE_LENGTH}
              value={code}
              onChange={(event) => setCode(normaliseCode(event.target.value))}
            />
          </div>
          <div className="lg-auth__field">
            <label className="lg-auth__label" htmlFor="reset-password">
              {message('auth.resetPasswordLabel')}
            </label>
            <input
              id="reset-password"
              className="lg-auth__input"
              type="password"
              autoComplete="new-password"
              maxLength={MAX_PASSWORD}
              value={password}
              aria-describedby={
                error === undefined ? 'reset-password-hint' : 'reset-password-hint reset-error'
              }
              onChange={(event) => setPassword(event.target.value)}
            />
            <p className="lg-auth__hint" id="reset-password-hint">
              {message('auth.passwordLimit')}
            </p>
          </div>
          <div className="lg-auth__field">
            <label className="lg-auth__label" htmlFor="reset-confirm">
              {message('auth.resetConfirmLabel')}
            </label>
            <input
              id="reset-confirm"
              className="lg-auth__input"
              type="password"
              autoComplete="new-password"
              maxLength={MAX_PASSWORD}
              value={confirmation}
              onChange={(event) => setConfirmation(event.target.value)}
            />
          </div>
          {error !== undefined && (
            <p className="lg-auth__error" id="reset-error" role="alert">
              {error}
            </p>
          )}
          <div className="lg-auth__resend">
            <span className="lg-auth__hint">{message('auth.codeResendHint')}</span>
            <button
              type="button"
              className="lg-auth__resend-action"
              aria-disabled={resending || wait > 0 || email.trim() === ''}
              disabled={resending || wait > 0 || email.trim() === ''}
              onClick={resend}
            >
              {resending
                ? message('auth.codeResendSent')
                : wait > 0
                  ? messageWith('auth.codeResendIn', { seconds: wait })
                  : message('auth.codeResend')}
            </button>
            {notice === undefined ? null : (
              <p className="lg-auth__countdown" role="status">
                {notice}
              </p>
            )}
          </div>
          <footer className="lg-auth__footer">
            <Button
              type="submit"
              className="lg-auth__submit"
              fullWidth
              loading={submitting}
              label={submitting ? message('auth.resetSubmitting') : message('auth.resetSubmit')}
            />
          </footer>
        </form>
        <Link className="lg-auth__back" to={SIGN_IN_PATH}>
          {message('auth.codeBackLogin')}
        </Link>
      </main>
    </div>
  );
}
