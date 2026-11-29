import { useEffect, useRef, useState, useSyncExternalStore } from 'react';
import type { FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { failureCopy, failureKind } from '../api/error_mapper';
import { useAuthSession } from '../app/providers';
import { SIGN_IN_PATH } from '../app/routes';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { AuthStage } from './auth_stage';
import './auth.css';

export function ForgotPasswordScreen() {
  const session = useAuthSession();
  const snapshot = useSyncExternalStore(session.subscribe, session.getSnapshot);
  const [email, setEmail] = useState('');
  const [sending, setSending] = useState(false);
  const [sent, setSent] = useState(false);
  const [error, setError] = useState<string | undefined>(undefined);
  const [wait, setWait] = useState(0);
  const fieldRef = useRef<HTMLInputElement>(null);
  const sentRef = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    fieldRef.current?.focus();
  }, []);

  useEffect(() => {
    if (sent) {
      sentRef.current?.focus();
    }
  }, [sent]);

  useEffect(() => {
    if (wait <= 0) {
      return undefined;
    }
    const timer = window.setInterval(() => setWait((value) => Math.max(0, value - 1)), 1000);
    return () => window.clearInterval(timer);
  }, [wait]);

  if (snapshot.state === 'authenticated') {
    return null;
  }

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (sending || wait > 0 || email.trim() === '') {
      return;
    }
    setSending(true);
    setError(undefined);
    void session
      .requestPasswordReset(email.trim())
      .then(() => setSent(true))
      .catch((cause: unknown) => {
        if (failureKind(cause) === 'rateLimited') {
          const seconds = Math.max(
            1,
            Math.ceil((cause as { retryAfterMs?: number }).retryAfterMs ?? 1000) / 1000,
          );
          setWait(seconds);
          setError(undefined);
        } else {
          setError(failureCopy(cause));
        }
      })
      .finally(() => setSending(false));
  };

  return (
    <div className="lg-auth">
      <AuthStage />
      <section className="lg-auth__panel" aria-labelledby="forgot-title">
        {sent ? (
          <>
            <div className="lg-auth__intro">
              <h1 className="lg-auth__title" id="forgot-title" ref={sentRef} tabIndex={-1}>
                {message('auth.codeTitleLogin')}
              </h1>
              <p className="lg-auth__subtitle">
                {messageWith('auth.forgotSentBodyEmail', { email: email.trim() })}
              </p>
            </div>
            <div className="lg-auth__actions">
              <Button
                variant="primary"
                fullWidth
                className="lg-auth__submit"
                to={`/reset-password?email=${encodeURIComponent(email.trim())}`}
                label={message('auth.forgotEnterCode')}
              >
                {message('auth.forgotEnterCode')}
              </Button>
              <Button
                variant="outline"
                fullWidth
                className="lg-auth__secondary"
                label={message('auth.forgotAnother')}
                onClick={() => {
                  setSent(false);
                  setEmail('');
                }}
              >
                {message('auth.forgotAnother')}
              </Button>
            </div>
            <Link className="lg-auth__back lg-auth__sent-back" to={SIGN_IN_PATH}>
              {message('auth.codeBackLogin')}
            </Link>
          </>
        ) : (
          <>
            <div className="lg-auth__intro">
              <h1 className="lg-auth__title" id="forgot-title">
                {message('auth.forgotTitle')}
              </h1>
              <p className="lg-auth__subtitle">{message('auth.forgotSubtitle')}</p>
            </div>
            <form className="lg-auth__form" onSubmit={submit}>
              <div className="lg-auth__field">
                <label className="lg-auth__label" htmlFor="forgot-email">
                  {message('auth.emailLabel')}
                </label>
                <input
                  id="forgot-email"
                  ref={fieldRef}
                  className="lg-auth__input"
                  type="email"
                  autoComplete="email"
                  required
                  value={email}
                  aria-invalid={error !== undefined}
                  aria-describedby={error === undefined ? undefined : 'forgot-error'}
                  onChange={(event) => setEmail(event.target.value)}
                />
              </div>
              {error !== undefined && (
                <p className="lg-auth__error" id="forgot-error" role="alert">
                  {error}
                </p>
              )}
              {wait > 0 && (
                <p className="lg-auth__error" id="forgot-countdown" aria-hidden="true">
                  {messageWith('auth.forgotRateLimited', { seconds: wait })}
                </p>
              )}
              {wait > 0 && (
                <p className="lg-visually-hidden" role="alert">
                  {message('auth.forgotRateLimitedNotice')}
                </p>
              )}
              <footer className="lg-auth__footer">
                <Button
                  type="submit"
                  className="lg-auth__submit"
                  fullWidth
                  loading={sending}
                  disabled={wait > 0}
                  label={sending ? message('auth.forgotSending') : message('auth.forgotSubmit')}
                />
              </footer>
            </form>
            <Link className="lg-auth__back" to={SIGN_IN_PATH}>
              {message('auth.codeBackLogin')}
            </Link>
          </>
        )}
      </section>
    </div>
  );
}
