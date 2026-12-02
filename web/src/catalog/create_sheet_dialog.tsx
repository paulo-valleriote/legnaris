import { useRef, useState } from 'react';
import type { UseQueryResult } from '@tanstack/react-query';
import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { DefensiveParseFailure, DomainFailure } from '../api/errors';
import { failureCopy } from '../api/error_mapper';
import type { Sheet } from '../api/models/sheet';
import type { TemplateLicense } from '../api/models/license';
import type { TemplateDetail } from '../api/models/template';
import { Link } from 'react-router-dom';
import { useApiClient } from '../app/providers';
import { isSheetLimitReached } from '../api/models/plan';
import type { SheetKind } from '../api/models/plan';
import { isFreePlan } from '../generate/generation_flow';
import { PLANS_PATH } from '../app/routes';
import { UpgradeDialog } from '../generate/upgrade_dialog';
import type { MessageKey } from '../l10n/strings';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Field } from '../ui/field';
import { Notice } from '../ui/notice';
import { Select } from '../ui/select';
import { ErrorState, LoadingState } from '../ui/state';
import { licenseHref, LicenseBadge } from './license_badge';
import { PLAN_QUERY_KEY, seedCreatedSheet, usePlanUsage, useTemplateDetail } from './queries';

const LIMIT_NOTICE_ID = 'sheet-kind-limit';

const KIND_LABEL_KEYS = {
  character: 'catalog.kindCharacter',
  npc: 'kind.npc',
  enemy: 'kind.enemy',
} as const satisfies Record<SheetKind, MessageKey>;

type DetailRenderPhase =
  | { readonly kind: 'loading' }
  | {
      readonly kind: 'loaded';
      readonly name: string;
      readonly license?: TemplateLicense;
      readonly kinds: readonly SheetKind[];
      readonly compatibilityLabel?: string;
    }
  | { readonly kind: 'error'; readonly copy: string }
  | { readonly kind: 'notFound'; readonly copy: string }
  | { readonly kind: 'parseError'; readonly copy: string };

function describeFailure(error: unknown): string {
  return failureCopy(error);
}

function resolveDetailPhase(query: UseQueryResult<TemplateDetail, Error>): DetailRenderPhase {
  if (query.isPending) {
    return { kind: 'loading' };
  }

  if (query.isError) {
    const copy = describeFailure(query.error);
    if (query.error instanceof DomainFailure && query.error.kind === 'notFound') {
      return { kind: 'notFound', copy };
    }
    if (query.error instanceof DefensiveParseFailure) {
      return { kind: 'parseError', copy };
    }
    return { kind: 'error', copy };
  }

  const data = query.data;
  return data === undefined
    ? { kind: 'loading' }
    : {
        kind: 'loaded',
        name: data.name,
        license: data.license,
        kinds: data.kinds,
        compatibilityLabel: data.gameSystem?.compatibilityLabel,
      };
}

interface DetailBodyProps {
  readonly phase: DetailRenderPhase;
  readonly templateId: string;
  readonly onRetry: () => void;
}

function DetailBody({ phase, templateId, onRetry }: DetailBodyProps) {
  switch (phase.kind) {
    case 'loading':
      return <LoadingState label={message('sheet.loading')} />;
    case 'loaded':
      return (
        <div className="lg-create-sheet__template">
          <div className="lg-create-sheet__template-main">
            <p className="lg-create-sheet__eyebrow">{message('sheet.templateLabel')}</p>
            <p className="lg-create-sheet__name" data-testid="detail-name">
              {phase.name}
            </p>
            {phase.license === undefined ? null : (
              <p className="lg-create-sheet__license" data-testid="detail-license">
                {message('legal.licenseLabel')} <LicenseBadge license={phase.license} />{' '}
                {message('catalog.templateNoticeSeparator')}{' '}
                <Link to={licenseHref(phase.license)}>{message('legal.readLicense')}</Link>
              </p>
            )}
            {phase.compatibilityLabel === undefined ? null : (
              <p className="lg-create-sheet__compatibility" data-testid="detail-compatibility">
                {phase.compatibilityLabel}
              </p>
            )}
          </div>
          <p className="lg-create-sheet__code">{templateId}</p>
        </div>
      );
    case 'error':
    case 'notFound':
    case 'parseError':
      return <ErrorState message={phase.copy} onRetry={onRetry} />;
  }
}

function blockedReason(hasName: boolean, limitReached: boolean): string | undefined {
  if (limitReached) {
    return message('sheet.limitReached');
  }
  return hasName ? undefined : message('sheet.nameRequired');
}

export interface CreateSheetDialogProps {
  readonly templateId: string;
  readonly onClose: () => void;
  readonly campaignId?: string;
  readonly allowedKinds?: readonly SheetKind[];
  readonly replaceWarning?: boolean;
  readonly onCreated?: (sheet: Sheet, kind: SheetKind) => Promise<void>;
}

export function CreateSheetDialog({
  templateId,
  onClose,
  campaignId,
  allowedKinds,
  replaceWarning = false,
  onCreated,
}: CreateSheetDialogProps) {
  const query = useTemplateDetail(templateId);
  const plan = usePlanUsage();
  const client = useApiClient();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [sheetName, setSheetName] = useState('');
  const [chosenKind, setChosenKind] = useState<SheetKind | undefined>(undefined);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isLinking, setIsLinking] = useState(false);
  const [submitError, setSubmitError] = useState<string | undefined>(undefined);
  const [linkError, setLinkError] = useState<string | undefined>(undefined);
  const [createdSheet, setCreatedSheet] = useState<Sheet | undefined>(undefined);
  const [createdKind, setCreatedKind] = useState<SheetKind | undefined>(undefined);
  const [upgradeOpen, setUpgradeOpen] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);
  const campaignMode = campaignId !== undefined;
  const phase = resolveDetailPhase(query);
  const trimmedName = sheetName.trim();
  const hasName = trimmedName !== '';
  const templateKinds = phase.kind === 'loaded' ? phase.kinds : [];
  const availableKinds =
    allowedKinds === undefined
      ? templateKinds
      : templateKinds.filter((candidate) => allowedKinds.includes(candidate));
  const kind = availableKinds.find((candidate) => candidate === chosenKind) ?? availableKinds[0];
  const limitReached = kind !== undefined && isSheetLimitReached(plan.data, kind);
  const kindUsage = kind === undefined ? undefined : plan.data?.sheets[kind];
  const kindHint =
    kindUsage === undefined
      ? undefined
      : messageWith('sheet.usage', { used: kindUsage.used, limit: kindUsage.limit });
  const canSubmit = kind !== undefined && hasName && !limitReached;
  const reason = canSubmit ? undefined : blockedReason(hasName, limitReached);

  const linkCreated = async (sheet: Sheet, sheetKind: SheetKind) => {
    if (onCreated === undefined) {
      return;
    }
    setIsLinking(true);
    setLinkError(undefined);
    try {
      await onCreated(sheet, sheetKind);
    } catch (error: unknown) {
      setLinkError(describeFailure(error));
    } finally {
      setIsLinking(false);
    }
  };

  const handleCreate = () => {
    if (kind === undefined || !canSubmit || isSubmitting || createdSheet !== undefined) {
      return;
    }
    setIsSubmitting(true);
    setSubmitError(undefined);
    void client
      .createSheet({
        templateId,
        kind,
        sheetName: trimmedName,
        ...(campaignId === undefined ? {} : { campaignId }),
      })
      .then((sheet) => {
        seedCreatedSheet(queryClient, sheet);
        void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
        if (onCreated === undefined) {
          navigate(`/sheets/${encodeURIComponent(sheet.id)}`);
          return;
        }
        setCreatedSheet(sheet);
        setCreatedKind(kind);
        void linkCreated(sheet, kind);
      })
      .catch((error: unknown) => {
        setSubmitError(describeFailure(error));
        setIsSubmitting(false);
        void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      });
  };

  const retryLink = () => {
    if (createdSheet === undefined || createdKind === undefined || isLinking) {
      return;
    }
    void linkCreated(createdSheet, createdKind);
  };

  const generateTo =
    kind === undefined
      ? undefined
      : `/generate/${encodeURIComponent(templateId)}?kind=${encodeURIComponent(kind)}`;
  const generateLabel = message('generate.entry');
  const generate = campaignMode ? null : kind === undefined ? (
    <Button variant="secondary" label={generateLabel} disabled />
  ) : limitReached ? (
    <Button variant="secondary" label={generateLabel} disabled ariaDescribedBy={LIMIT_NOTICE_ID} />
  ) : isFreePlan(plan.data) ? (
    <Button variant="secondary" name={generateLabel} onClick={() => setUpgradeOpen(true)}>
      <span className="lg-create-sheet__generate">
        <span>{generateLabel}</span>
        <span className="lg-create-sheet__pro">{message('generate.upgrade.badge')}</span>
      </span>
    </Button>
  ) : (
    <Button variant="secondary" label={generateLabel} to={generateTo} />
  );

  return (
    <>
      <Dialog
        open
        title={message('sheet.dialogTitle')}
        onClose={onClose}
        closeLabel={message('sheet.close')}
        initialFocusRef={inputRef}
        actions={
          createdSheet === undefined ? (
            <>
              {generate}
              <Button
                variant="primary"
                label={isSubmitting ? message('sheet.creating') : message('sheet.create')}
                disabled={!canSubmit || isSubmitting}
                loading={isSubmitting}
                disabledReason={isSubmitting || limitReached ? undefined : reason}
                ariaDescribedBy={limitReached ? LIMIT_NOTICE_ID : undefined}
                onClick={handleCreate}
              />
            </>
          ) : linkError === undefined ? undefined : (
            <Button
              variant="primary"
              label={message('campaign.createLinkRetry')}
              loading={isLinking}
              disabled={isLinking}
              onClick={retryLink}
            />
          )
        }
      >
        <div className="lg-create-sheet">
          <DetailBody
            phase={phase}
            templateId={templateId}
            onRetry={() => {
              void query.refetch();
            }}
          />
          {replaceWarning ? (
            <Notice tone="warning" live="off">
              {message('campaign.createReplaceWarning')}
            </Notice>
          ) : null}
          <Field
            label={message('sheet.nameLabel')}
            id="sheet-name"
            inputRef={inputRef}
            value={sheetName}
            placeholder={message('sheet.namePlaceholder')}
            disabled={createdSheet !== undefined}
            onChange={setSheetName}
          />
          {kind === undefined ? null : availableKinds.length === 1 ? (
            <div
              className="lg-form-field lg-create-sheet__kind"
              role="group"
              aria-labelledby="sheet-kind-label"
              aria-describedby={kindHint === undefined ? undefined : 'sheet-kind-hint'}
            >
              <span className="lg-form-field__label" id="sheet-kind-label">
                {message('catalog.kindLabel')}
              </span>
              <span className="lg-create-sheet__kind-value">{message(KIND_LABEL_KEYS[kind])}</span>
              {kindHint === undefined ? null : (
                <span id="sheet-kind-hint" className="lg-form-field__hint">
                  {kindHint}
                </span>
              )}
            </div>
          ) : (
            <Select
              label={message('catalog.kindLabel')}
              id="sheet-kind"
              value={kind}
              hint={kindHint}
              disabled={createdSheet !== undefined}
              onChange={(value) => {
                setChosenKind(value as SheetKind);
                setSubmitError(undefined);
              }}
            >
              {availableKinds.map((option) => (
                <option key={option} value={option}>
                  {message(KIND_LABEL_KEYS[option])}
                </option>
              ))}
            </Select>
          )}
          {limitReached ? (
            <Notice
              tone="warning"
              live="off"
              action={
                <Link className="lg-notice__link" to={PLANS_PATH}>
                  {message('common.seePlans')}
                </Link>
              }
            >
              <span id={LIMIT_NOTICE_ID}>{message('sheet.limitReached')}</span>
            </Notice>
          ) : null}
          {isLinking ? (
            <Notice tone="info" live="polite">
              {message('campaign.createLinking')}
            </Notice>
          ) : null}
          {linkError === undefined ? null : (
            <ErrorState message={`${message('campaign.createLinkFailed')} ${linkError}`} />
          )}
          {submitError !== undefined && (
            <p className="lg-create-sheet__error" role="alert" data-testid="create-error">
              {submitError}
            </p>
          )}
        </div>
      </Dialog>
      <UpgradeDialog open={upgradeOpen} onClose={() => setUpgradeOpen(false)} />
    </>
  );
}
