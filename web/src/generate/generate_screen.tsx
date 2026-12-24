import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useLocation, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { failureCopy, failureMessage, generationErrorKind } from '../api/error_mapper';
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
import { Notice } from '../ui/notice';
import { PageHeader } from '../ui/page_header';
import { Select } from '../ui/select';
import { ErrorState, LoadingState } from '../ui/state';
import {
  POLL_INTERVAL_MS,
  conceptState,
  decideWait,
  generationKind,
  isFreePlan,
  isTransientFailure,
  trimConcept,
} from './generation_flow';
import { ConceptFields } from './concept_fields';
import { CONSENT_VERSION, consentDisclosure } from './llm_consent';
import type { ConsentDisclosure } from './llm_consent';
import { browserPartyLevelStorage, readPartyLevel, writePartyLevel } from './party_level_store';
import { PendingGenerationNotice } from './pending_generation_notice';
import { alreadyInCopy } from './pending_copy';
import { ReviewSheet } from './review_sheet';
import type { ReviewSaveInput } from './review_sheet';
import { UpgradeDialog } from './upgrade_dialog';
import { PollErrorView, TimedOutView, WaitingView } from './waiting_view';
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

interface Prefill {
  readonly concept: string;
  readonly partyLevel: number | undefined;
  readonly threat: GenerationThreat | undefined;
}

interface Submission {
  readonly concept: string;
  readonly partyLevel: number;
  readonly threat: GenerationThreat;
}

interface PreviewState {
  readonly generationId: string;
  readonly sheetKind: SheetKind;
  readonly values: Record<string, unknown>;
  readonly suggestedName: string;
  readonly dirty: boolean;
  readonly prefill: Prefill | undefined;
}

interface WaitClock {
  readonly since: number;
  readonly sinceFixed: boolean;
  readonly concept: string | undefined;
}

type Step =
  | { readonly kind: 'concept' }
  | {
      readonly kind: 'waiting';
      readonly generationId: string;
      readonly startedAt: number;
      readonly clock: WaitClock;
    }
  | { readonly kind: 'timedOut'; readonly generationId: string; readonly clock: WaitClock }
  | {
      readonly kind: 'pollError';
      readonly generationId: string;
      readonly clock: WaitClock;
      readonly copy: string;
    }
  | { readonly kind: 'failed'; readonly body: string; readonly prefill: Prefill | undefined }
  | {
      readonly kind: 'alreadyAccepted';
      readonly sheetKind: SheetKind;
      readonly sheetId: string | undefined;
      readonly name: string | undefined;
    }
  | { readonly kind: 'error'; readonly copy: string }
  | ({ readonly kind: 'preview' } & PreviewState);

function threatOf(value: string | undefined): GenerationThreat | undefined {
  return THREATS.find((threat) => threat === value);
}

function prefillOf(
  generation: Generation,
  fallbackConcept: string | undefined,
): Prefill | undefined {
  const concept = generation.concept ?? fallbackConcept;
  if (concept === undefined || concept.trim() === '') {
    return undefined;
  }
  return {
    concept,
    partyLevel: generation.partyLevel,
    threat: threatOf(generation.threat),
  };
}

function failedBody(errorCode: string | undefined): string {
  const kind = generationErrorKind(errorCode);
  return kind === 'generationFailed' ? message('generate.failedRefunded') : failureMessage(kind);
}

function nameOf(generation: Generation): string | undefined {
  const identity = generation.values?.['identity'];
  const valueName =
    typeof identity === 'object' && identity !== null && 'name' in identity
      ? identity.name
      : undefined;
  for (const candidate of [valueName, generation.suggestedName]) {
    if (typeof candidate === 'string' && candidate.trim() !== '') {
      return candidate.trim();
    }
  }
  return undefined;
}

function stepForGeneration(generation: Generation, fallbackConcept: string | undefined): Step {
  if (generation.status === 'accepted') {
    return {
      kind: 'alreadyAccepted',
      sheetKind: generation.kind,
      sheetId: generation.sheetId,
      name: nameOf(generation),
    };
  }
  if (generation.status === 'failed' || generation.values === undefined) {
    return {
      kind: 'failed',
      body: failedBody(generation.errorCode),
      prefill: prefillOf(generation, fallbackConcept),
    };
  }
  return {
    kind: 'preview',
    generationId: generation.id,
    sheetKind: generation.kind,
    values: structuredClone(generation.values),
    suggestedName: generation.suggestedName ?? '',
    dirty: false,
    prefill: prefillOf(generation, fallbackConcept),
  };
}

function resumeClock(): WaitClock {
  return { since: Date.now(), sinceFixed: false, concept: undefined };
}

function observeWait(clock: WaitClock, generation: Generation, now: number): WaitClock {
  const created = generation.createdAt;
  const useCreated = !clock.sinceFixed && created !== undefined && created.getTime() <= now;
  return {
    since: useCreated ? created.getTime() : clock.since,
    sinceFixed: clock.sinceFixed || useCreated,
    concept: clock.concept ?? generation.concept,
  };
}

function liveCopy(kind: Step['kind']): string {
  switch (kind) {
    case 'waiting':
      return message('generate.live.started');
    case 'timedOut':
      return message('generate.live.stillWorking');
    case 'preview':
      return message('generate.live.ready');
    case 'failed':
      return message('generate.live.failed');
    case 'concept':
    case 'alreadyAccepted':
    case 'pollError':
    case 'error':
      return '';
  }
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
      : { kind: 'waiting', generationId: handedOver, startedAt: Date.now(), clock: resumeClock() };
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
  const [pendingSubmission, setPendingSubmission] = useState<Submission | undefined>(undefined);
  const [leaveProceed, setLeaveProceed] = useState<(() => void) | undefined>(undefined);
  const [upgradeOpen, setUpgradeOpen] = useState(false);
  const [draftGone, setDraftGone] = useState(false);

  const dirtyRef = useRef(false);
  const reviewDirty = step.kind === 'preview' && step.dirty;
  useLayoutEffect(() => {
    dirtyRef.current = reviewDirty;
  }, [reviewDirty]);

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
        if (!cancelled && error instanceof DomainFailure && error.kind === 'notFound') {
          setStep({ kind: 'concept' });
          setDraftGone(true);
          void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
        } else if (!cancelled) {
          const copy = failureCopy(error);
          setStep((current) =>
            isTransientFailure(error)
              ? {
                  kind: 'pollError',
                  generationId: waitingId,
                  clock: current.kind === 'waiting' ? current.clock : resumeClock(),
                  copy,
                }
              : { kind: 'error', copy },
          );
        }
        return;
      }
      if (cancelled) {
        return;
      }
      setKnownKind(generation.kind);
      const outcome = decideWait(generation, Date.now() - waitingStart);
      if (outcome === 'keepWaiting') {
        setStep((current) =>
          current.kind === 'waiting'
            ? { ...current, clock: observeWait(current.clock, generation, Date.now()) }
            : current,
        );
        timer = setTimeout(() => void poll(), POLL_INTERVAL_MS);
      } else if (outcome === 'timedOut') {
        setStep((current) => ({
          kind: 'timedOut',
          generationId: waitingId,
          clock: observeWait(
            current.kind === 'waiting' ? current.clock : resumeClock(),
            generation,
            Date.now(),
          ),
        }));
      } else {
        setStep((current) =>
          stepForGeneration(
            generation,
            current.kind === 'waiting' ? current.clock.concept : undefined,
          ),
        );
        void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      }
    };

    void poll();
    return () => {
      cancelled = true;
      if (timer !== undefined) {
        clearTimeout(timer);
      }
    };
  }, [client, queryClient, waitingId, waitingStart]);

  useEffect(() => {
    if (generationIdFromState(location.state) !== undefined) {
      navigate(
        { pathname: location.pathname, search: location.search },
        { replace: true, state: null },
      );
    }
  }, [location.pathname, location.search, location.state, navigate]);

  const startWaiting = useCallback(
    (generationId: string, clock: WaitClock = resumeClock()) => {
      setDraftGone(false);
      setKnownKind(queryKind);
      setStep({ kind: 'waiting', generationId, startedAt: Date.now(), clock });
    },
    [queryKind],
  );

  const handedOverKey = useRef(location.key);
  useEffect(() => {
    const handedOver = generationIdFromState(location.state);
    if (handedOverKey.current === location.key || handedOver === undefined) {
      return;
    }
    handedOverKey.current = location.key;
    startWaiting(handedOver);
  }, [location.key, location.state, startWaiting]);

  async function handleSubmitFailure(error: unknown, submission: Submission) {
    if (error instanceof DomainFailure && error.kind === 'planUpgradeRequired') {
      setUpgradeOpen(true);
      return;
    }
    if (error instanceof DomainFailure && error.kind === 'llmConsentRequired') {
      setPendingSubmission(submission);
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

  async function submitConcept(submission: Submission) {
    setSubmitting(true);
    setSubmitError(undefined);
    try {
      const generationId = await client.createGeneration({
        templateId,
        kind: queryKind,
        concept: submission.concept,
        ...(queryKind === 'character'
          ? {}
          : { partyLevel: submission.partyLevel, threat: submission.threat }),
      });
      setSubmitting(false);
      void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      startWaiting(generationId, {
        since: Date.now(),
        sinceFixed: true,
        concept: submission.concept,
      });
    } catch (error: unknown) {
      setSubmitting(false);
      await handleSubmitFailure(error, submission);
    }
  }

  function requestGeneration(submission: Submission) {
    if (isFreePlan(plan.data)) {
      setUpgradeOpen(true);
      return;
    }
    if (plan.data?.llmConsentRequired === true) {
      setPendingSubmission(submission);
      setConsentOpen(true);
      return;
    }
    void submitConcept(submission);
  }

  function onGenerate() {
    requestGeneration({ concept: trimConcept(concept), partyLevel, threat });
  }

  function tryAgain(prefill: Prefill | undefined) {
    if (prefill === undefined) {
      toConcept(undefined);
      return;
    }
    const level = prefill.partyLevel ?? partyLevel;
    const nextThreat = prefill.threat ?? threat;
    setConcept(prefill.concept);
    setPartyLevel(level);
    setThreat(nextThreat);
    setStep({ kind: 'concept' });
    requestGeneration({
      concept: trimConcept(prefill.concept),
      partyLevel: level,
      threat: nextThreat,
    });
  }

  async function onAcceptConsent() {
    setConsentBusy(true);
    setConsentError(undefined);
    try {
      await client.grantLlmConsent(CONSENT_VERSION);
      await queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      setConsentBusy(false);
      setConsentOpen(false);
      const submission = pendingSubmission;
      setPendingSubmission(undefined);
      if (submission !== undefined) {
        void submitConcept(submission);
      }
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

  function toConcept(prefill: Prefill | undefined) {
    setConcept(prefill?.concept ?? '');
    if (prefill?.partyLevel !== undefined) {
      setPartyLevel(prefill.partyLevel);
    }
    if (prefill?.threat !== undefined) {
      setThreat(prefill.threat);
    }
    setStep({ kind: 'concept' });
  }

  function startAnother() {
    toConcept(undefined);
  }

  const state = conceptState(concept);
  const canSubmit = state === 'ok' && !submitting;
  const copyKind: SheetKind =
    step.kind === 'preview' || step.kind === 'alreadyAccepted'
      ? step.sheetKind
      : step.kind === 'concept'
        ? queryKind
        : knownKind;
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
      <p className="lg-generate__sr-only" aria-live="polite">
        {liveCopy(step.kind)}
      </p>
      {step.kind === 'concept' && (
        <section
          className="lg-generate__step"
          aria-label={generationCopy('generate.title', copyKind)}
        >
          {draftGone ? (
            <Notice tone="info" live="polite">
              {message('generate.draftGone')}
            </Notice>
          ) : null}
          <PendingGenerationNotice
            here={{ templateId, kind: queryKind }}
            onOpenHere={(generationId) => startWaiting(generationId)}
          />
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
          <ConceptFields kind={queryKind} concept={concept} onConcept={setConcept} />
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
        <WaitingView kind={copyKind} concept={step.clock.concept} since={step.clock.since} />
      )}
      {step.kind === 'pollError' && (
        <PollErrorView
          concept={step.clock.concept}
          since={step.clock.since}
          copy={step.copy}
          onCheckAgain={() => startWaiting(step.generationId, step.clock)}
        />
      )}
      {step.kind === 'timedOut' && (
        <TimedOutView
          kind={copyKind}
          concept={step.clock.concept}
          onCheckAgain={() => startWaiting(step.generationId, step.clock)}
        />
      )}
      {step.kind === 'failed' && (
        <section className="lg-generate__state">
          <Notice tone="danger" live="polite" className="lg-generate__failed">
            <span className="lg-generate__failed-title">{message('generate.failedTitle')}</span>
            <span className="lg-generate__failed-body">{step.body}</span>
          </Notice>
          {step.prefill === undefined ? null : (
            <section className="lg-generate__kept" aria-label={message('generate.conceptKept')}>
              <p className="lg-generate__kept-label">{message('generate.conceptKept')}</p>
              <p className="lg-generate__kept-text">{step.prefill.concept}</p>
            </section>
          )}
          <div className="lg-generate__actions">
            <Button
              variant="primary"
              label={message('generate.tryAgain')}
              onClick={() => tryAgain(step.prefill)}
            />
            {step.prefill === undefined ? null : (
              <Button
                variant="secondary"
                label={message('generate.editConcept')}
                onClick={() => toConcept(step.prefill)}
              />
            )}
          </div>
        </section>
      )}
      {step.kind === 'alreadyAccepted' && (
        <section role="status" className="lg-generate__state">
          <p className="lg-generate__state-heading">
            {step.name === undefined
              ? alreadyInCopy(step.sheetKind)
              : messageWith('generate.alreadyInNamed', { name: step.name })}
          </p>
          <p className="lg-generate__state-text">{message('generate.alreadyInBody')}</p>
          <div className="lg-generate__actions">
            {step.sheetId === undefined ? null : (
              <Button
                variant="primary"
                label={message('sheet.ownOpen')}
                to={`/sheets/${encodeURIComponent(step.sheetId)}`}
              />
            )}
            <Button
              variant={step.sheetId === undefined ? 'primary' : 'secondary'}
              label={message('generate.generateAnother')}
              onClick={startAnother}
            />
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
          onRegenerate={() => toConcept(step.prefill)}
          onSave={(input) => onSave(step, input)}
        />
      )}
      {step.kind === 'preview' && template.data === undefined && template.isError && (
        <section className="lg-generate__state">
          <ErrorState
            message={failureCopy(template.error)}
            onRetry={() => void template.refetch()}
          />
        </section>
      )}
      {step.kind === 'preview' && template.data === undefined && !template.isError && (
        <LoadingState label={message('common.loading')} />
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
            setPendingSubmission(undefined);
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
