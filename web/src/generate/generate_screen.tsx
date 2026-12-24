import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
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
import { generationCopy, message } from '../l10n/strings';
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
  trimConcept,
} from './generation_flow';
import { ConceptFields } from './concept_fields';
import { CONSENT_VERSION, consentDisclosure } from './llm_consent';
import type { ConsentDisclosure } from './llm_consent';
import { browserPartyLevelStorage, readPartyLevel, writePartyLevel } from './party_level_store';
import { ReviewSheet } from './review_sheet';
import type { ReviewSaveInput } from './review_sheet';
import { UpgradeDialog } from './upgrade_dialog';
import { TimedOutView, WaitingView } from './waiting_view';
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
  const [leaveProceed, setLeaveProceed] = useState<(() => void) | undefined>(undefined);
  const [upgradeOpen, setUpgradeOpen] = useState(false);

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

  function startWaiting(generationId: string, clock: WaitClock = resumeClock()) {
    setKnownKind(queryKind);
    setStep({ kind: 'waiting', generationId, startedAt: Date.now(), clock });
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
    const submitted = trimConcept(concept);
    try {
      const generationId = await client.createGeneration({
        templateId,
        kind: queryKind,
        concept: submitted,
        ...(queryKind === 'character' ? {} : { partyLevel, threat }),
      });
      setSubmitting(false);
      void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      startWaiting(generationId, { since: Date.now(), sinceFixed: true, concept: submitted });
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
  const canSubmit = state === 'ok' && !submitting;
  const activeId = plan.data?.activeGenerationId ?? null;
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
      {step.kind === 'timedOut' && (
        <TimedOutView
          kind={copyKind}
          concept={step.clock.concept}
          onCheckAgain={() => startWaiting(step.generationId, step.clock)}
        />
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
