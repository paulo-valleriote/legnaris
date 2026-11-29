import { useCallback, useEffect, useRef, useState } from 'react';
import type { ClipboardEvent, FormEvent } from 'react';
import { failureCopy, failureKind, failureMessage } from '../api/error_mapper';
import type { StepUpAction, StepUpChallenge } from '../api/models/step_up';
import { useApiClient } from '../app/providers';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Notice } from '../ui/notice';
import './step_up.css';

const CODE_LENGTH = 6;

function normaliseCode(raw: string): string {
  return raw.replace(/\D/g, '').slice(0, CODE_LENGTH);
}

function retrySeconds(cause: unknown): number {
  const value = (cause as { retryAfterMs?: number }).retryAfterMs;
  return Number.isFinite(value) ? Math.max(1, Math.ceil((value as number) / 1000)) : 60;
}

export type StepUpReopenReason = 'expired' | 'invalid';

export interface StepUpPromptProps {
  readonly action: StepUpAction;
  readonly applying: boolean;
  readonly reopened: StepUpReopenReason | undefined;
  readonly onGranted: (token: string) => void;
  readonly onCancel: () => void;
}

export function StepUpPrompt({
  action,
  applying,
  reopened,
  onGranted,
  onCancel,
}: StepUpPromptProps) {
  const client = useApiClient();
  const [challenge, setChallenge] = useState<StepUpChallenge | null>(null);
  const [sending, setSending] = useState(true);
  const [sendFailure, setSendFailure] = useState<string | undefined>(undefined);
  const [code, setCode] = useState('');
  const [verifying, setVerifying] = useState(false);
  const [failure, setFailure] = useState<string | undefined>(undefined);
  const [notice, setNotice] = useState<string | undefined>(undefined);
  const [resendUntil, setResendUntil] = useState(0);
  const [sendWaitUntil, setSendWaitUntil] = useState(0);
  const [verifyWaitUntil, setVerifyWaitUntil] = useState(0);
  const [expiresAt, setExpiresAt] = useState(0);
  const [now, setNow] = useState(() => Date.now());
  const inputRef = useRef<HTMLInputElement>(null);
  const sequence = useRef(0);
  const issued = useRef(false);

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, []);

  const issue = useCallback(
    (isResend: boolean) => {
      const seq = sequence.current + 1;
      sequence.current = seq;
      setSending(true);
      setSendFailure(undefined);
      setFailure(undefined);
      if (!isResend) {
        setCode('');
      }

      void client
        .requestStepUp(action)
        .then((next) => {
          if (sequence.current !== seq) {
            return;
          }
          const at = Date.now();
          setChallenge(next);
          setNow(at);
          setResendUntil(at + Math.max(0, next.resendAfter) * 1000);
          setExpiresAt(at + Math.max(0, next.expiresIn) * 1000);
          setSending(false);
          setNotice(isResend ? message('stepUp.resendSent') : undefined);
        })
        .catch((cause: unknown) => {
          if (sequence.current !== seq) {
            return;
          }
          setSending(false);
          if (failureKind(cause) === 'rateLimited') {
            const seconds = retrySeconds(cause);
            setSendWaitUntil(Date.now() + seconds * 1000);
            setNow(Date.now());
            setSendFailure(messageWith('stepUp.rateLimited', { seconds }));
            return;
          }
          setSendFailure(
            failureKind(cause) === 'notFound' ? message('stepUp.unavailable') : failureCopy(cause),
          );
        });
    },
    [action, client],
  );

  useEffect(() => {
    if (issued.current) {
      return;
    }
    issued.current = true;
    issue(false);
  }, [issue]);

  useEffect(() => {
    if (challenge !== null) {
      inputRef.current?.focus();
    }
  }, [challenge]);

  const sendRemaining = Math.max(0, Math.ceil((sendWaitUntil - now) / 1000));
  const verifyRemaining = Math.max(0, Math.ceil((verifyWaitUntil - now) / 1000));
  const resendRemaining = Math.max(
    0,
    Math.ceil((Math.max(resendUntil, sendWaitUntil, verifyWaitUntil) - now) / 1000),
  );
  const codeExpired = challenge !== null && expiresAt > 0 && now >= expiresAt;
  const busy = verifying || applying;
  const resendUnavailable = resendRemaining > 0 || sending || busy;
  const minutes = challenge === null ? 0 : Math.max(1, Math.floor(challenge.expiresIn / 60));
  const describedBy = [
    'step-up-instruction',
    codeExpired ? 'step-up-expired' : undefined,
    failure === undefined ? undefined : 'step-up-failure',
  ]
    .filter((value): value is string => value !== undefined)
    .join(' ');

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (challenge === null || busy || codeExpired || verifyRemaining > 0) {
      return;
    }
    if (code.length !== CODE_LENGTH) {
      setFailure(message('stepUp.codeFormat'));
      return;
    }

    setFailure(undefined);
    setNotice(undefined);
    setVerifying(true);

    void client
      .verifyStepUp({ challengeId: challenge.challengeId, code })
      .then((grant) => {
        onGranted(grant.token);
      })
      .catch((cause: unknown) => {
        if (failureKind(cause) === 'invalidCode') {
          setFailure(message('stepUp.codeInvalid'));
        } else if (failureKind(cause) === 'rateLimited') {
          const seconds = retrySeconds(cause);
          setVerifyWaitUntil(Date.now() + seconds * 1000);
          setNow(Date.now());
          setFailure(messageWith('stepUp.rateLimited', { seconds }));
        } else if (failureKind(cause) === 'notFound') {
          setFailure(message('stepUp.unavailable'));
        } else {
          setFailure(failureCopy(cause));
        }
        inputRef.current?.focus();
      })
      .finally(() => setVerifying(false));
  };

  const resend = () => {
    if (resendUnavailable) {
      return;
    }
    issue(true);
  };

  const status = notice ?? (resendRemaining === 0 ? message('stepUp.resendReady') : undefined);

  return (
    <form className="lg-stepup" onSubmit={submit} noValidate>
      {reopened === undefined ? null : (
        <Notice tone="warning" surface="app" live="polite">
          {reopened === 'invalid'
            ? failureMessage('stepUpInvalid')
            : message('stepUp.grantExpired')}
        </Notice>
      )}

      {sending ? (
        <p className="lg-stepup__status" role="status">
          {message('stepUp.sendingPlain')}
        </p>
      ) : challenge === null ? (
        <div className="lg-stepup__failed">
          <p className="lg-stepup__error" role="alert" data-testid="step-up-send-failure">
            {sendRemaining > 0
              ? messageWith('stepUp.rateLimited', { seconds: sendRemaining })
              : (sendFailure ?? message('stepUp.unavailable'))}
          </p>
          <Button
            variant="secondary"
            label={message('common.retry')}
            disabled={sendRemaining > 0}
            onClick={() => issue(false)}
          />
        </div>
      ) : (
        <>
          <p className="lg-stepup__instruction" id="step-up-instruction">
            {messageWith('stepUp.instruction', {
              email: challenge.emailMasked,
              minutes,
            })}
          </p>

          {codeExpired ? (
            <Notice tone="danger" surface="app" id="step-up-expired">
              {message('stepUp.codeExpired')}
            </Notice>
          ) : null}

          <div className="lg-stepup__field">
            <label className="lg-stepup__label" htmlFor="step-up-code">
              {message('stepUp.codeLabel')}
            </label>
            <div className="lg-stepup__code">
              <input
                id="step-up-code"
                ref={inputRef}
                className="lg-stepup__code-input"
                type="text"
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={CODE_LENGTH}
                pattern="[0-9]*"
                value={code}
                aria-describedby={describedBy}
                aria-invalid={failure !== undefined}
                onChange={(event) => setCode(normaliseCode(event.target.value))}
                onPaste={(event: ClipboardEvent<HTMLInputElement>) => {
                  event.preventDefault();
                  setCode(normaliseCode(event.clipboardData.getData('text')));
                }}
              />
              <div className="lg-stepup__slots" aria-hidden="true">
                {Array.from({ length: CODE_LENGTH }, (_unused, index) => (
                  <span
                    key={index}
                    className="lg-stepup__slot"
                    data-invalid={failure !== undefined}
                  >
                    {code.charAt(index)}
                  </span>
                ))}
              </div>
            </div>
          </div>

          {failure === undefined ? null : (
            <p className="lg-stepup__error" role="alert" id="step-up-failure">
              {failure}
            </p>
          )}

          <div className="lg-stepup__resend">
            <span className="lg-stepup__hint">{message('stepUp.resendHint')}</span>
            <button
              type="button"
              className="lg-stepup__resend-action"
              aria-disabled={resendUnavailable}
              data-testid="step-up-resend"
              onClick={resend}
            >
              {message('stepUp.resend')}
            </button>
            {resendRemaining > 0 ? (
              <p className="lg-stepup__countdown" aria-hidden="true">
                {messageWith('stepUp.resendIn', { seconds: resendRemaining })}
              </p>
            ) : null}
            <p className="lg-stepup__status" role="status">
              {status}
            </p>
          </div>

          {sendFailure === undefined ? null : (
            <p className="lg-stepup__error" role="alert" data-testid="step-up-resend-failure">
              {sendRemaining > 0
                ? messageWith('stepUp.rateLimited', { seconds: sendRemaining })
                : sendFailure}
            </p>
          )}
        </>
      )}

      <div className="lg-stepup__actions">
        <Button
          variant="secondary"
          label={message('common.cancel')}
          disabled={applying}
          onClick={onCancel}
        />
        <Button
          type="submit"
          label={busy ? message('stepUp.verifying') : message('stepUp.submit')}
          loading={busy}
          disabled={challenge === null || sending || codeExpired || verifyRemaining > 0}
        />
      </div>
    </form>
  );
}
