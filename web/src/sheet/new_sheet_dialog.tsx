import { useRef, useState, type ReactNode } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from 'react-router-dom';
import { useApiClient } from '../app/providers';
import { isSheetLimitReached } from '../api/models/plan';
import type { PlanUsage, SheetKind } from '../api/models/plan';
import type { TemplateSummary } from '../api/models/template';
import { isFreePlan } from '../generate/generation_flow';
import { PLANS_PATH } from '../app/routes';
import { UpgradeDialog } from '../generate/upgrade_dialog';
import { FIFTH_TEMPLATE_ID } from '../landing/start_intent';
import type { MessageKey } from '../l10n/strings';
import { message, messageWith } from '../l10n/strings';
import { createSheetAndSeed, KIND_LABEL_KEYS } from '../catalog/create_sheet_shared';
import { failureCopy } from '../api/error_mapper';
import { licenseHref, licenseLabel } from '../catalog/license_badge';
import { useCatalog, usePlanUsage } from '../catalog/queries';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Field } from '../ui/field';
import { Notice } from '../ui/notice';
import { RadioCards } from '../ui/radio_cards';
import type { RadioCardOption } from '../ui/radio_cards';
import { Select } from '../ui/select';
import { EmptyState, ErrorState, LoadingState } from '../ui/state';
import './new_sheet_dialog.css';

const USAGE_KEYS = {
  character: 'sheet.usage.character',
  npc: 'sheet.usage.npc',
  enemy: 'sheet.usage.enemy',
} as const satisfies Record<SheetKind, MessageKey>;

type StartMode = 'blank' | 'ai';

function selectTemplate(
  templates: readonly TemplateSummary[],
  chosenId: string | undefined,
): TemplateSummary | undefined {
  return (
    templates.find((candidate) => candidate.id === chosenId) ??
    templates.find((candidate) => candidate.id === FIFTH_TEMPLATE_ID) ??
    templates[0]
  );
}

function selectKind(
  kinds: readonly SheetKind[],
  chosen: SheetKind | undefined,
): SheetKind | undefined {
  return kinds.find((candidate) => candidate === chosen) ?? kinds[0];
}

function usageHint(plan: PlanUsage | undefined, kind: SheetKind): string | undefined {
  const usage = plan?.sheets[kind];
  return usage === undefined
    ? undefined
    : messageWith(USAGE_KEYS[kind], { used: usage.used, limit: usage.limit });
}

export interface NewSheetDialogProps {
  readonly onClose: () => void;
  readonly characterOnly?: boolean;
  readonly initialName?: string;
}

export function NewSheetDialog({
  onClose,
  characterOnly = false,
  initialName = '',
}: NewSheetDialogProps) {
  const catalog = useCatalog();
  const plan = usePlanUsage();
  const client = useApiClient();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [chosenTemplateId, setChosenTemplateId] = useState<string | undefined>(undefined);
  const [chosenKind, setChosenKind] = useState<SheetKind | undefined>(undefined);
  const [startMode, setStartMode] = useState<StartMode>('blank');
  const [sheetName, setSheetName] = useState(initialName);
  const [nameTouched, setNameTouched] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | undefined>(undefined);
  const [upgradeOpen, setUpgradeOpen] = useState(false);
  const submittingRef = useRef(false);
  const inputRef = useRef<HTMLInputElement>(null);

  const listed = catalog.data ?? [];
  const templates = characterOnly
    ? listed.filter((entry) => entry.kinds.includes('character'))
    : listed;
  const template = selectTemplate(templates, chosenTemplateId);
  const offered = template?.kinds ?? [];
  const kinds = characterOnly ? offered.filter((entry) => entry === 'character') : offered;
  const kind = selectKind(kinds, chosenKind);
  const limitReached = kind !== undefined && isSheetLimitReached(plan.data, kind);
  const freePlan = isFreePlan(plan.data);
  const aiAvailable = kind !== undefined;
  const mode: StartMode = startMode === 'ai' && !aiAvailable ? 'blank' : startMode;
  const trimmedName = sheetName.trim();
  const hasName = trimmedName !== '';
  const showNameError = nameTouched && !hasName;
  const blankCanCreate = kind !== undefined && hasName && !limitReached && !isSubmitting;
  const showUpgradeFirst = mode === 'ai' && freePlan && !limitReached;

  const aiOptions: RadioCardOption<StartMode>[] = [
    {
      value: 'blank',
      title: message('sheet.blankTitle'),
      description: message('sheet.blankBody'),
    },
    {
      value: 'ai',
      title: message('generate.entry'),
      description: aiAvailable ? message('sheet.aiBody') : message('sheet.aiUnavailable'),
      disabled: !aiAvailable,
      badge: freePlan ? message('generate.upgrade.badge') : undefined,
    },
  ];

  const handleCreate = () => {
    if (kind === undefined || template === undefined || !blankCanCreate) {
      return;
    }
    if (submittingRef.current) {
      return;
    }
    submittingRef.current = true;
    setIsSubmitting(true);
    setSubmitError(undefined);
    void createSheetAndSeed({
      client,
      queryClient,
      templateId: template.id,
      kind,
      sheetName: trimmedName,
    })
      .then((sheet) => {
        navigate(`/sheets/${encodeURIComponent(sheet.id)}`, { replace: true });
      })
      .catch((error: unknown) => {
        submittingRef.current = false;
        setIsSubmitting(false);
        setSubmitError(failureCopy(error));
      });
  };

  const handleContinue = () => {
    if (template === undefined || kind === undefined) {
      return;
    }
    navigate(`/generate/${encodeURIComponent(template.id)}?kind=${encodeURIComponent(kind)}`);
  };

  const limitNotice = limitReached ? (
    <Notice
      tone="warning"
      live="off"
      action={
        freePlan ? (
          <Link className="lg-notice__link" to={PLANS_PATH}>
            {message('common.seePlans')}
          </Link>
        ) : undefined
      }
    >
      {message('sheet.limitReached')}
    </Notice>
  ) : null;

  let actions: ReactNode;
  if (mode === 'blank') {
    const reason = limitReached ? message('sheet.limitReached') : undefined;
    actions = (
      <>
        <Button variant="ghost" label={message('common.cancel')} onClick={onClose} />
        <Button
          variant="primary"
          label={isSubmitting ? message('sheet.creating') : message('sheet.create')}
          className="lg-new-sheet__create"
          disabled={!blankCanCreate}
          loading={isSubmitting}
          disabledReason={isSubmitting ? undefined : reason}
          onClick={handleCreate}
        />
      </>
    );
  } else if (showUpgradeFirst) {
    actions = (
      <>
        <Button variant="ghost" label={message('common.cancel')} onClick={onClose} />
        <Button
          variant="primary"
          label={message('generate.upgrade.seePlans')}
          onClick={() => setUpgradeOpen(true)}
        />
      </>
    );
  } else {
    actions = (
      <>
        <Button variant="ghost" label={message('common.cancel')} onClick={onClose} />
        <Button
          variant="primary"
          label={message('sheet.continue')}
          className="lg-new-sheet__create"
          disabled={kind === undefined || limitReached}
          disabledReason={limitReached ? message('sheet.limitReached') : undefined}
          onClick={handleContinue}
        />
      </>
    );
  }

  return (
    <>
      <Dialog
        open
        title={message('sheet.dialogTitle')}
        onClose={onClose}
        closeLabel={message('sheet.close')}
        initialFocusRef={inputRef}
        actions={actions}
      >
        <div className="lg-new-sheet">
          {catalog.isPending ? (
            <LoadingState label={message('catalog.loading')} />
          ) : catalog.isError ? (
            <ErrorState
              message={failureCopy(catalog.error)}
              onRetry={() => {
                void catalog.refetch();
              }}
            />
          ) : templates.length === 0 ? (
            <EmptyState message={message('catalog.empty')} />
          ) : (
            <>
              <div className="lg-new-sheet__pickers">
                <div className="lg-new-sheet__template">
                  <Select
                    label={message('sheet.templateLabel')}
                    id="new-sheet-template"
                    value={template?.id}
                    disabled={isSubmitting}
                    onChange={(value) => {
                      setChosenTemplateId(value);
                      setSubmitError(undefined);
                    }}
                    options={templates.map((option) => ({ value: option.id, label: option.name }))}
                  />
                  {template?.license === undefined ? null : (
                    <p className="lg-new-sheet__meta" data-testid="template-license">
                      {licenseLabel(template.license)}
                      {message('catalog.templateNoticeSeparator')}
                      <Link to={licenseHref(template.license)}>{message('sheet.licenseLink')}</Link>
                    </p>
                  )}
                  {template?.gameSystem === undefined ? null : (
                    <p className="lg-new-sheet__meta" data-testid="template-compatibility">
                      {template.gameSystem.compatibilityLabel}
                    </p>
                  )}
                </div>
                {kind === undefined ? (
                  <p className="lg-new-sheet__meta" data-testid="template-no-kinds">
                    {message('sheet.noKinds')}
                  </p>
                ) : kinds.length === 1 ? (
                  <div
                    className="lg-form-field lg-new-sheet__kind"
                    role="group"
                    aria-labelledby="new-sheet-kind-label"
                  >
                    <span className="lg-form-field__label" id="new-sheet-kind-label">
                      {message('catalog.kindLabel')}
                    </span>
                    <span className="lg-new-sheet__kind-value">
                      {message(KIND_LABEL_KEYS[kind])}
                    </span>
                    {usageHint(plan.data, kind) === undefined ? null : (
                      <span className="lg-form-field__hint">{usageHint(plan.data, kind)}</span>
                    )}
                  </div>
                ) : (
                  <Select
                    label={message('catalog.kindLabel')}
                    id="new-sheet-kind"
                    value={kind}
                    hint={usageHint(plan.data, kind)}
                    disabled={isSubmitting}
                    onChange={(value) => {
                      setChosenKind(value as SheetKind);
                      setSubmitError(undefined);
                    }}
                    options={kinds.map((option) => ({
                      value: option,
                      label: message(KIND_LABEL_KEYS[option]),
                    }))}
                  />
                )}
              </div>
              {limitNotice}
              <RadioCards<StartMode>
                label={message('sheet.howToStart')}
                value={mode}
                options={aiOptions}
                onChange={(next) => {
                  setStartMode(next);
                  setSubmitError(undefined);
                }}
              />
              {mode === 'blank' ? (
                <Field
                  label={message('sheet.nameLabel')}
                  id="new-sheet-name"
                  inputRef={inputRef}
                  value={sheetName}
                  placeholder={message('sheet.namePlaceholder')}
                  error={showNameError ? message('sheet.nameRequired') : undefined}
                  disabled={isSubmitting}
                  onChange={(value) => {
                    setSheetName(value);
                    setNameTouched(true);
                    setSubmitError(undefined);
                  }}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter' && blankCanCreate) {
                      event.preventDefault();
                      handleCreate();
                    }
                  }}
                />
              ) : null}
              {submitError === undefined ? null : (
                <p className="lg-new-sheet__error" role="alert" data-testid="create-error">
                  {submitError}
                </p>
              )}
            </>
          )}
        </div>
      </Dialog>
      <UpgradeDialog open={upgradeOpen} onClose={() => setUpgradeOpen(false)} />
    </>
  );
}
