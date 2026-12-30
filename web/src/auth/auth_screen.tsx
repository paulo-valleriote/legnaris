import { useEffect, useRef, useState, useSyncExternalStore } from 'react';
import type { FormEvent, KeyboardEvent } from 'react';
import { failureCopy, failureKind } from '../api/error_mapper';
import type { FailureKind } from '../api/errors';
import { Link } from 'react-router-dom';
import { useAuthSession } from '../app/providers';
import { DEMO_PATH, FORGOT_PASSWORD_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { Notice } from '../ui/notice';
import { passwordProblem } from './password';
import type { RestoredForm } from './auth_session';
import { isSheetPath } from './next_path';
import { AuthStage } from './auth_stage';
import './auth.css';

export type AuthMode = 'login' | 'register';

export type { RestoredForm };

interface AuthScreenProps {
  readonly restore?: RestoredForm | null;
  readonly initialMode?: AuthMode;
  readonly next?: string | null;
}

interface Refusal {
  readonly copy: string;
  readonly kind: FailureKind;
  readonly field?: 'email' | 'password';
}

function missingCredential(email: string, password: string): Refusal | undefined {
  const noEmail = email.trim() === '';
  const noPassword = password === '';

  if (noEmail && noPassword) {
    return { copy: message('auth.missingCredentials'), kind: 'invalidEdit' };
  }
  if (noEmail) {
    return { copy: message('auth.missingEmail'), kind: 'invalidEdit', field: 'email' };
  }
  if (noPassword) {
    return { copy: message('auth.missingPassword'), kind: 'invalidEdit', field: 'password' };
  }
  return undefined;
}

function refusalOf(mode: AuthMode, cause: unknown): Refusal {
  const kind = failureKind(cause);

  if (mode === 'login' && kind === 'unauthorized') {
    return { copy: message('auth.wrongCredentials'), kind };
  }
  return { copy: failureCopy(cause), kind };
}

const MODES: readonly { readonly mode: AuthMode }[] = [{ mode: 'login' }, { mode: 'register' }];

function subtitle(mode: AuthMode, next: string | null): string {
  if (isSheetPath(next)) {
    return mode === 'login'
      ? message('auth.subtitleLoginSheet')
      : message('auth.subtitleRegisterSheet');
  }
  return mode === 'login' ? message('auth.subtitleLogin') : message('auth.subtitleRegister');
}

export function AuthScreen({ restore, initialMode = 'login', next = null }: AuthScreenProps) {
  const session = useAuthSession();
  const snapshot = useSyncExternalStore(session.subscribe, session.getSnapshot);
  const [mode, setMode] = useState<AuthMode>(restore?.origin ?? initialMode);
  const [email, setEmail] = useState(restore?.email ?? '');
  const [username, setUsername] = useState(restore?.username ?? '');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<Refusal | undefined>(undefined);
  const [showPassword, setShowPassword] = useState(false);
  const [passwordFocus, setPasswordFocus] = useState(0);
  const busy = snapshot.state === 'authenticating';
  const emailRef = useRef<HTMLInputElement>(null);
  const passwordRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (restore !== undefined && restore !== null) {
      emailRef.current?.focus();
    }
  }, [restore]);

  useEffect(() => {
    if (passwordFocus > 0) {
      passwordRef.current?.focus();
    }
  }, [passwordFocus]);

  const switchMode = (next: AuthMode) => {
    setMode(next);
    setError(undefined);
  };

  const switchToSignIn = () => {
    setMode('login');
    setError(undefined);
    setPasswordFocus((value) => value + 1);
  };

  const emailInvalid = error !== undefined && error.field !== 'password';
  const passwordInvalid = error !== undefined && error.field !== 'email';

  const passwordDescribedBy =
    [
      mode === 'register' ? 'auth-password-hint' : undefined,
      passwordInvalid ? 'auth-error' : undefined,
    ]
      .filter((value): value is string => value !== undefined)
      .join(' ') || undefined;

  const onTabKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) {
      return;
    }
    event.preventDefault();
    const current = MODES.findIndex((tab) => tab.mode === mode);
    let target = (current + (event.key === 'ArrowRight' ? 1 : -1) + MODES.length) % MODES.length;
    if (event.key === 'Home') {
      target = 0;
    } else if (event.key === 'End') {
      target = MODES.length - 1;
    }
    const nextMode = MODES[target].mode;
    switchMode(nextMode);
    document.getElementById(`auth-tab-${nextMode}`)?.focus();
  };

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    if (busy) {
      return;
    }

    if (mode === 'login') {
      const missing = missingCredential(email, password);

      if (missing !== undefined) {
        setError(missing);
        return;
      }
    } else {
      const problem = passwordProblem(password);

      if (problem !== undefined) {
        setError({
          copy: message(problem === 'short' ? 'auth.resetShort' : 'auth.passwordTooLong'),
          kind: 'invalidEdit',
        });
        return;
      }
    }

    setError(undefined);
    const pending =
      mode === 'login'
        ? session.login({ email, password })
        : session.register({ email, username, password });

    void pending.catch((cause: unknown) => {
      setError(refusalOf(mode, cause));
    });
  };

  return (
    <div className="lg-auth">
      <AuthStage />
      <main className="lg-auth__panel" aria-labelledby="auth-title">
        <div className="lg-auth__intro">
          <h1 className="lg-auth__title" id="auth-title">
            {mode === 'login' ? message('auth.titleLogin') : message('auth.titleRegister')}
          </h1>
          <p className="lg-auth__subtitle">{subtitle(mode, next)}</p>
          {mode === 'register' && (
            <p className="lg-auth__reassurance">{message('auth.reassurance')}</p>
          )}
          {snapshot.notice === 'deferred' && (
            <Notice tone="info" surface="stage" live="polite" id="auth-deferred">
              {message('auth.deferredNotice')}
            </Notice>
          )}
        </div>

        <div className="lg-auth__modes" role="tablist" aria-label={message('auth.modeGroupLabel')}>
          {MODES.map((tab) => (
            <button
              key={tab.mode}
              type="button"
              role="tab"
              id={`auth-tab-${tab.mode}`}
              className="lg-auth__mode"
              aria-selected={mode === tab.mode}
              aria-controls="auth-tabpanel"
              onKeyDown={onTabKeyDown}
              tabIndex={mode === tab.mode ? 0 : -1}
              onClick={() => switchMode(tab.mode)}
            >
              {tab.mode === 'login' ? message('auth.modeLogin') : message('auth.modeRegister')}
            </button>
          ))}
        </div>

        <div role="tabpanel" id="auth-tabpanel" aria-labelledby={`auth-tab-${mode}`}>
          <form className="lg-auth__form" onSubmit={submit}>
            <div className="lg-auth__field">
              <label className="lg-auth__label" htmlFor="auth-email">
                {message('auth.emailLabel')}
              </label>
              <input
                id="auth-email"
                ref={emailRef}
                className="lg-auth__input"
                type="email"
                autoComplete="email"
                value={email}
                aria-invalid={emailInvalid}
                aria-describedby={emailInvalid ? 'auth-error' : undefined}
                onChange={(event) => setEmail(event.target.value)}
              />
            </div>

            {mode === 'register' && (
              <div className="lg-auth__field">
                <label className="lg-auth__label" htmlFor="auth-username">
                  {message('auth.usernameLabel')}
                </label>
                <input
                  id="auth-username"
                  className="lg-auth__input"
                  type="text"
                  autoComplete="username"
                  value={username}
                  onChange={(event) => setUsername(event.target.value)}
                />
              </div>
            )}

            <div className="lg-auth__field">
              <label className="lg-auth__label" htmlFor="auth-password">
                {message('auth.passwordLabel')}
              </label>
              <div className="lg-auth__secret">
                <input
                  id="auth-password"
                  ref={passwordRef}
                  className="lg-auth__input"
                  type={showPassword ? 'text' : 'password'}
                  autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
                  value={password}
                  maxLength={mode === 'register' ? 72 : undefined}
                  aria-invalid={passwordInvalid}
                  aria-describedby={passwordDescribedBy}
                  onChange={(event) => setPassword(event.target.value)}
                />
                <button
                  type="button"
                  className="lg-auth__reveal"
                  aria-pressed={showPassword}
                  aria-controls="auth-password"
                  onClick={() => setShowPassword((value) => !value)}
                >
                  {message('auth.showPassword')}
                </button>
              </div>
              {mode === 'register' ? (
                <p className="lg-auth__hint" id="auth-password-hint">
                  {message('auth.passwordLimit')}
                </p>
              ) : null}
            </div>

            {mode === 'login' && (
              <p className="lg-auth__forgot">
                <Link className="lg-auth__try-link" to={FORGOT_PASSWORD_PATH}>
                  {message('auth.forgotLink')}
                </Link>
              </p>
            )}

            {error !== undefined && (
              <div className="lg-auth__refusal">
                <p className="lg-auth__error" id="auth-error" role="alert" data-testid="auth-error">
                  {error.copy}
                </p>
                {error.kind === 'conflict' && (
                  <button
                    type="button"
                    className="lg-auth__inline-action"
                    data-testid="auth-conflict-action"
                    onClick={switchToSignIn}
                  >
                    {message('auth.conflictSignIn')}
                  </button>
                )}
              </div>
            )}

            <footer className="lg-auth__footer">
              <Button
                type="submit"
                className="lg-auth__submit"
                fullWidth
                loading={busy}
                label={
                  mode === 'login' ? message('auth.submitLogin') : message('auth.submitRegister')
                }
              />
            </footer>
          </form>
        </div>

        {mode === 'register' && !isSheetPath(next) && (
          <p className="lg-auth__try-first">
            <Link className="lg-auth__try-link" to={DEMO_PATH}>
              {message('auth.tryFirst')}
            </Link>
          </p>
        )}
      </main>
    </div>
  );
}
