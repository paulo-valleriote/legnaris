import { useCallback, useEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useLocation, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { failureCopy, generationErrorKind } from '../api/error_mapper';
import { DomainFailure } from '../api/errors';
import type { Generation } from '../api/models/generation';
import type { GenerationThreat } from '../api/client';
import type { SheetKind } from '../api/models/plan';
import { useApiClient } from '../app/providers';
import { PLAN_QUERY_KEY, usePlanUsage, useTemplateDetail } from '../catalog/queries';
import { PrivacyDialog } from '../legal/privacy_dialog';
import { generationCopy, message, messageWith } from '../l10n/strings';
import { registerLeaveGuard } from '../shell/leave_guard';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Field } from '../ui/field';
import { Notice } from '../ui/notice';
import { PageHeader } from '../ui/page_header';
import { Select } from '../ui/select';
import { ErrorState } from '../ui/state';
import {
  POLL_INTERVAL_MS,
  conceptLength,
  conceptState,
  decideWait,
  generationKind,
  isFreePlan,
  trimConcept,
} from './generation_flow';
import { CONSENT_VERSION, consentDisclosure } from './llm_consent';
import type { ConsentDisclosure } from './llm_consent';
import { browserPartyLevelStorage, readPartyLevel, writePartyLevel } from './party_level_store';
import { ReviewSheet } from './review_sheet';
import type { ReviewSaveInput } from './review_sheet';
import { UpgradeDialog } from './upgrade_dialog';
import './generate.css';

const PARTY_LEVELS = Array.from({ length: 20 }, (_, index) => ({
  value: String(index + 1),
  label: String(index + 1),
}));

const THREATS: readonly GenerationThreat[] = ['civilian', 'standard', 'strong', 'legendary'];

const THREAT_OPTIONS = THREATS.map((threat) => ({
  value: threat,
  label: message(`generate.threat.${threat}` as const),
}));

interface PreviewState {
  readonly generationId: string;
  readonly sheetKind: SheetKind;
  readonly values: Record<string, unknown>;
  readonly suggestedName: string;
  readonly dirty: boolean;
}

type Step =
  | { readonly kind: 'concept' }
  | { readonly kind: 'waiting'; readonly generationId: string; readonly startedAt: number }
  | { readonly kind: 'timedOut'; readonly generationId: string }
  | { readonly kind: 'failed'; readonly copy: string }
  | { readonly kind: 'alreadyAccepted'; readonly sheetKind: SheetKind }
  | { readonly kind: 'error'; readonly copy: string }
  | ({ readonly kind: 'preview' } & PreviewState);

function stepForGeneration(generation: Generation): Step {
  if (generation.status === 'accepted') {
    return { kind: 'alreadyAccepted', sheetKind: generation.kind };
  }
  if (generation.status === 'failed' || generation.values === undefined) {
    const kind = generationErrorKind(generation.errorCode);
    return { kind: 'failed', copy: failureCopy(new DomainFailure({ kind })) };
  }
  return {
    kind: 'preview',
    generationId: generation.id,
    sheetKind: generation.kind,
    values: structuredClone(generation.values),
    suggestedName: generation.suggestedName ?? '',
    dirty: false,
  };
}

function generationIdFromState(state: unknown): string | undefined {
  if (typeof state !== 'object' || state === null || !('generationId' in state)) {
    return undefined;
  }
  const id = state.generationId;
  return typeof id === 'string' && id !== '' ? id : undefined;
}

function ConsentDialog({
  open,
  disclosure,
  busy,
  error,
  onAccept,
  onDecline,
}: {
  readonly open: boolean;
  readonly disclosure: ConsentDisclosure;
  readonly busy: boolean;
  readonly error: string | undefined;
  readonly onAccept: () => void;
  readonly onDecline: () => void;
}) {
  const [privacyOpen, setPrivacyOpen] = useState(false);

  return (
    <>
      <Dialog
        open={open}
        title={disclosure.title}
        onClose={onDecline}
        actions={
          <>
            <Button variant="secondary" label={message('common.notNow')} onClick={onDecline} />
            <Button
              variant="primary"
              label={disclosure.acceptLabel}
              loading={busy}
              onClick={onAccept}
            />
          </>
        }
      >
        <div className="lg-generate__consent">
          <p className="lg-generate__consent-intro">{disclosure.intro}</p>
          <dl className="lg-generate__consent-points">
            {disclosure.points.map((point) => (
              <div className="lg-generate__consent-point" key={point.heading}>
                <dt>{point.heading}</dt>
                <dd>{point.body}</dd>
              </div>
            ))}
          </dl>
          <Button
            variant="ghost"
            label={disclosure.detailsLinkText}
            ariaHasPopup="dialog"
            onClick={() => setPrivacyOpen(true)}
          />
          {error !== undefined && (
            <p role="alert" className="lg-generate__error">
              {error}
            </p>
          )}
        </div>
      </Dialog>
      {open && privacyOpen ? <PrivacyDialog onClose={() => setPrivacyOpen(false)} /> : null}
    </>
  );
}

export function GenerateScreen() {
  const { templateId = '' } = useParams();
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const client = useApiClient();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const plan = usePlanUsage();
  const template = useTemplateDetail(templateId);
  const queryKind = generationKind(searchParams.get('kind'));

  const [step, setStep] = useState<Step>(() => {
    const handedOver = generationIdFromState(location.state);
    return handedOver === undefined
      ? { kind: 'concept' }
      : { kind: 'waiting', generationId: handedOver, startedAt: Date.now() };
  });
  const [concept, setConcept] = useState('');
  const [levelStorage] = useState(() => browserPartyLevelStorage());
  const [partyLevel, setPartyLevel] = useState(() => readPartyLevel(levelStorage));
  const [threat, setThreat] = useState<GenerationThreat>('standard');
  const [knownKind, setKnownKind] = useState<SheetKind>(queryKind);
  const [submitError, setSubmitError] = useState<string | undefined>(undefined);
  const [submitting, setSubmitting] = useState(false);
  const [consentOpen, setConsentOpen] = useState(false);
  const [consentBusy, setConsentBusy] = useState(false);
  const [consentError, setConsentError] = useState<string | undefined>(undefined);
  const [leaveProceed, setLeaveProceed] = useState<(() => void) | undefined>(undefined);
  const [upgradeOpen, setUpgradeOpen] = useState(false);

  const dirtyRef = useRef(false);
  dirtyRef.current = step.kind === 'preview' && step.dirty;

  useEffect(
    () =>
      registerLeaveGuard({
        intercepts: () => dirtyRef.current,
        requestLeave: (proceed) => setLeaveProceed(() => proceed),
      }),
    [],
  );

  const onReviewDirty = useCallback(
    (dirty: boolean) =>
      setStep((current) => (current.kind === 'preview' ? { ...current, dirty } : current)),
    [],
  );

  const waitingId = step.kind === 'waiting' ? step.generationId : undefined;
  const waitingStart = step.kind === 'waiting' ? step.startedAt : undefined;

  useEffect(() => {
    if (waitingId === undefined || waitingStart === undefined) {
      return undefined;
    }
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | undefined;

    const poll = async () => {
      let generation: Generation;
      try {
        generation = await client.getGeneration(waitingId);
      } catch (error: unknown) {
        if (!cancelled) {
          setStep({ kind: 'error', copy: failureCopy(error) });
        }
        return;
      }
      if (cancelled) {
        return;
      }
      setKnownKind(generation.kind);
      const outcome = decideWait(generation, Date.now() - waitingStart);
      if (outcome === 'keepWaiting') {
        timer = setTimeout(() => void poll(), POLL_INTERVAL_MS);
      } else if (outcome === 'timedOut') {
        setStep({ kind: 'timedOut', generationId: waitingId });
      } else {
        setStep(stepForGeneration(generation));
      }
    };

    void poll();
    return () => {
      cancelled = true;
      if (timer !== undefined) {
        clearTimeout(timer);
      }
    };
  }, [client, waitingId, waitingStart]);

  function startWaiting(generationId: string) {
    setKnownKind(queryKind);
    setStep({ kind: 'waiting', generationId, startedAt: Date.now() });
  }

  async function handleSubmitFailure(error: unknown) {
    if (error instanceof DomainFailure && error.kind === 'planUpgradeRequired') {
      setUpgradeOpen(true);
      return;
    }
    if (error instanceof DomainFailure && error.kind === 'llmConsentRequired') {
      setConsentOpen(true);
      return;
    }
    if (error instanceof DomainFailure && error.kind === 'generationInProgress') {
      let refreshed;
      try {
        refreshed = await queryClient.fetchQuery({
          queryKey: PLAN_QUERY_KEY,
          queryFn: () => client.getMyPlan(),
          staleTime: 0,
        });
      } catch (refreshError: unknown) {
        setSubmitError(failureCopy(refreshError));
        return;
      }
      if (refreshed.activeGenerationId !== null) {
        startWaiting(refreshed.activeGenerationId);
        return;
      }
    }
    setSubmitError(failureCopy(error));
  }

  async function submitConcept() {
    setSubmitting(true);
    setSubmitError(undefined);
    try {
      const generationId = await client.createGeneration({
        templateId,
        kind: queryKind,
        concept: trimConcept(concept),
        ...(queryKind === 'character' ? {} : { partyLevel, threat }),
      });
      setSubmitting(false);
      void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      startWaiting(generationId);
    } catch (error: unknown) {
      setSubmitting(false);
      await handleSubmitFailure(error);
    }
  }

  function onGenerate() {
    if (isFreePlan(plan.data)) {
      setUpgradeOpen(true);
      return;
    }
    if (plan.data?.llmConsentRequired === true) {
      setConsentOpen(true);
      return;
    }
    void submitConcept();
  }

  async function onAcceptConsent() {
    setConsentBusy(true);
    setConsentError(undefined);
    try {
      await client.grantLlmConsent(CONSENT_VERSION);
      await queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      setConsentBusy(false);
      setConsentOpen(false);
      void submitConcept();
    } catch (error: unknown) {
      setConsentBusy(false);
      setConsentError(failureCopy(error));
    }
  }

  async function onSave(preview: PreviewState, input: ReviewSaveInput) {
    const accepted = await client.acceptGeneration(preview.generationId, input);
    await queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
    navigate(`/sheets/${accepted.sheetId}`);
  }

  function toConcept() {
    setStep({ kind: 'concept' });
  }

  const state = conceptState(concept);
  const length = conceptLength(concept);
  const canSubmit = state === 'ok' && !submitting;
  const activeId = plan.data?.activeGenerationId ?? null;
  const copyKind: SheetKind =
    step.kind === 'preview' || step.kind === 'alreadyAccepted'
      ? step.sheetKind
      : step.kind === 'concept'
        ? queryKind
        : knownKind;
  const counterTone =
    state === 'tooLong'
      ? ' lg-generate__counter--danger'
      : state === 'tooShort' && length > 0
        ? ' lg-generate__counter--warning'
        : '';
  const submitBlockedReason =
    submitting || state === 'tooLong'
      ? undefined
      : state === 'ok'
        ? undefined
        : message('generate.tooShort');

  return (
    <div className="lg-generate">
      <PageHeader
        title={generationCopy('generate.title', copyKind)}
        backTo="/"
        backLabel={message('generate.backToCatalog')}
      />
      {step.kind === 'concept' && (
        <section
          className="lg-generate__step"
          aria-label={generationCopy('generate.title', copyKind)}
        >
          {activeId !== null && (
            <Notice
              tone="info"
              live="polite"
              action={
                <Button
                  variant="secondary"
                  label={message('generate.resumeOpen')}
                  onClick={() => startWaiting(activeId)}
                />
              }
            >
              {generationCopy('generation.resumeNotice', copyKind)}
            </Notice>
          )}
          {queryKind === 'character' ? null : (
            <div className="lg-generate__pair">
              <div className="lg-generate__field">
                <Select
                  label={message('generate.partyLevelLabel')}
                  id="generate-party-level"
                  value={String(partyLevel)}
                  options={PARTY_LEVELS}
                  hint={message('generate.partyLevelHint')}
                  onChange={(next) => {
                    const level = Number(next);
                    setPartyLevel(level);
                    writePartyLevel(levelStorage, level);
                  }}
                />
              </div>
              <div className="lg-generate__field">
                <Select
                  label={message('generate.threatLabel')}
                  id="generate-threat"
                  value={threat}
                  options={THREAT_OPTIONS}
                  hint={message('generate.threatHint')}
                  onChange={(next) => setThreat(next as GenerationThreat)}
                />
              </div>
            </div>
          )}
          <div className="lg-generate__field">
            <Field
              label={generationCopy('generate.conceptLabel', copyKind)}
              id="generate-concept"
              multiline
              rows={6}
              value={concept}
              onChange={setConcept}
              hint={generationCopy('generate.conceptExample', copyKind)}
              error={state === 'tooLong' ? message('generate.tooLong') : undefined}
              describedBy="generate-concept-language generate-concept-count"
            />
            <div className="lg-generate__meta">
              <div className="lg-generate__helpers">
                <p id="generate-concept-language" className="lg-generate__helper">
                  {message('generate.languageNote')}
                </p>
              </div>
              <p
                id="generate-concept-count"
                className={`lg-generate__counter${counterTone}`}
                data-testid="generate-concept-count"
              >
                {messageWith('generate.counter', { count: length })}
                {state === 'tooShort' && length > 0 && ` ${message('generate.tooShort')}`}
              </p>
            </div>
          </div>
          {submitError !== undefined && (
            <p role="alert" className="lg-generate__error">
              {submitError}
            </p>
          )}
          <div className="lg-generate__actions">
            <Button
              variant="primary"
              label={submitting ? message('generate.submitting') : message('generate.submit')}
              disabled={!canSubmit}
              loading={submitting}
              disabledReason={submitBlockedReason}
              onClick={onGenerate}
            />
          </div>
        </section>
      )}
      {step.kind === 'waiting' && (
        <section role="status" className="lg-generate__state">
          <p className="lg-generate__state-text">{generationCopy('generate.waiting', copyKind)}</p>
          <div className="lg-generate__actions">
            <Button variant="ghost" label={message('generate.backToCatalog')} to="/" />
          </div>
        </section>
      )}
      {step.kind === 'timedOut' && (
        <section role="status" className="lg-generate__state">
          <p className="lg-generate__state-text">{generationCopy('generate.timedOut', copyKind)}</p>
          <div className="lg-generate__actions">
            <Button
              variant="secondary"
              label={message('generate.keepWaiting')}
              onClick={() => startWaiting(step.generationId)}
            />
            <Button variant="ghost" label={message('generate.backToCatalog')} to="/" />
          </div>
        </section>
      )}
      {step.kind === 'failed' && (
        <section className="lg-generate__state">
          <ErrorState message={step.copy} onRetry={toConcept} />
        </section>
      )}
      {step.kind === 'alreadyAccepted' && (
        <section role="status" className="lg-generate__state">
          <p className="lg-generate__state-text">
            {generationCopy('generate.alreadySaved', copyKind)}
          </p>
          <div className="lg-generate__actions">
            <Button variant="ghost" label={message('generate.backToCatalog')} to="/" />
          </div>
        </section>
      )}
      {step.kind === 'error' && (
        <section className="lg-generate__state">
          <ErrorState message={step.copy} />
          <div className="lg-generate__actions">
            <Button variant="ghost" label={message('generate.backToCatalog')} to="/" />
          </div>
        </section>
      )}
      {step.kind === 'preview' && template.data !== undefined && (
        <ReviewSheet
          key={step.generationId}
          template={template.data}
          preview={step}
          onDirtyChange={onReviewDirty}
          onRegenerate={toConcept}
          onSave={(input) => onSave(step, input)}
        />
      )}
      {consentOpen && (
        <ConsentDialog
          open={consentOpen}
          disclosure={consentDisclosure()}
          busy={consentBusy}
          error={consentError}
          onAccept={() => void onAcceptConsent()}
          onDecline={() => {
            setConsentOpen(false);
            setConsentError(undefined);
          }}
        />
      )}
      <Dialog
        open={leaveProceed !== undefined}
        title={message('generate.leaveTitle')}
        description={message('generate.leaveBody')}
        onClose={() => setLeaveProceed(undefined)}
        actions={
          <>
            <Button
              variant="primary"
              label={message('generate.leaveStay')}
              onClick={() => setLeaveProceed(undefined)}
            />
            <Button
              variant="danger"
              label={message('generate.leaveConfirm')}
              onClick={() => {
                const proceed = leaveProceed;
                setLeaveProceed(undefined);
                proceed?.();
              }}
            />
          </>
        }
      />
      <UpgradeDialog open={upgradeOpen} onClose={() => setUpgradeOpen(false)} />
    </div>
  );
}
