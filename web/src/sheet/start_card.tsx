import { useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from 'react-router-dom';
import { failureCopy } from '../api/error_mapper';
import { isSheetLimitReached } from '../api/models/plan';
import { useApiClient } from '../app/providers';
import { PLANS_PATH } from '../app/routes';
import { createSheetAndSeed } from '../catalog/create_sheet_shared';
import { useCatalog, usePlanUsage } from '../catalog/queries';
import { isFreePlan } from '../generate/generation_flow';
import { UpgradeDialog } from '../generate/upgrade_dialog';
import { FIFTH_TEMPLATE_ID } from '../landing/start_intent';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { Field } from '../ui/field';
import { Notice } from '../ui/notice';
import { ErrorState, LoadingState } from '../ui/state';

export interface StartCardProps {
  readonly onChangeTemplate: (name: string) => void;
  readonly onOpenNewSheet: () => void;
}

export function StartCard({ onChangeTemplate, onOpenNewSheet }: StartCardProps) {
  const client = useApiClient();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const catalog = useCatalog();
  const plan = usePlanUsage();
  const [name, setName] = useState('');
  const [missingName, setMissingName] = useState(false);
  const [creating, setCreating] = useState(false);
  const [failure, setFailure] = useState<string | undefined>(undefined);
  const [upgradeOpen, setUpgradeOpen] = useState(false);
  const creatingRef = useRef(false);

  const playable = (catalog.data ?? []).filter((entry) => entry.kinds.includes('character'));
  const template = playable.find((entry) => entry.id === FIFTH_TEMPLATE_ID) ?? playable[0];
  const freePlan = isFreePlan(plan.data);
  const limitReached = isSheetLimitReached(plan.data, 'character');
  const limitReason = limitReached ? message('sheet.limitReached') : undefined;

  const create = (event: FormEvent) => {
    event.preventDefault();
    if (template === undefined || limitReached || creatingRef.current) {
      return;
    }
    const sheetName = name.trim();
    if (sheetName === '') {
      setMissingName(true);
      return;
    }
    creatingRef.current = true;
    setCreating(true);
    setFailure(undefined);
    void createSheetAndSeed({
      client,
      queryClient,
      templateId: template.id,
      kind: 'character',
      sheetName,
    })
      .then((sheet) => {
        navigate(`/sheets/${encodeURIComponent(sheet.id)}`);
      })
      .catch((error: unknown) => {
        creatingRef.current = false;
        setCreating(false);
        setFailure(failureCopy(error));
      });
  };

  const generate = () => {
    if (template === undefined) {
      return;
    }
    if (freePlan) {
      setUpgradeOpen(true);
      return;
    }
    navigate(`/generate/${encodeURIComponent(template.id)}?kind=character`);
  };

  if (catalog.isPending) {
    return <LoadingState label={message('catalog.loading')} />;
  }
  if (catalog.isError) {
    return (
      <ErrorState message={failureCopy(catalog.error)} onRetry={() => void catalog.refetch()} />
    );
  }

  return (
    <section className="lg-sheets__start" aria-labelledby="sheets-start">
      <h2 className="lg-sheets__card-title" id="sheets-start">
        {message('sheets.startTitle')}
      </h2>
      {limitReached ? (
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
      ) : null}
      {template === undefined ? (
        <Button variant="primary" label={message('sheets.newSheet')} onClick={onOpenNewSheet} />
      ) : (
        <>
          <form className="lg-sheets__form" onSubmit={create} noValidate>
            <Field
              label={message('sheet.nameLabel')}
              id="start-sheet-name"
              value={name}
              placeholder={message('sheet.namePlaceholder')}
              error={missingName ? message('sheet.nameRequired') : undefined}
              disabled={creating}
              onChange={(value) => {
                setName(value);
                setMissingName(false);
                setFailure(undefined);
              }}
            />
            <Button
              type="submit"
              fullWidth
              label={creating ? message('sheet.creating') : message('sheet.create')}
              loading={creating}
              disabledReason={creating ? undefined : limitReason}
            />
          </form>
          {failure === undefined ? null : (
            <p className="lg-sheets__error" role="alert">
              {failure}
            </p>
          )}
          <Button
            variant="secondary"
            fullWidth
            disabled={creating || limitReached}
            onClick={generate}
          >
            {message('generate.entry')}
            {freePlan ? (
              <span className="lg-sheets__badge">{message('generate.upgrade.badge')}</span>
            ) : null}
          </Button>
          <p className="lg-sheets__template">
            <span>{template.name}</span>
            <Button
              variant="ghost"
              size="sm"
              disabled={creating}
              onClick={() => onChangeTemplate(name)}
            >
              {message('sheets.startChangeTemplate')}
            </Button>
          </p>
        </>
      )}
      <UpgradeDialog open={upgradeOpen} onClose={() => setUpgradeOpen(false)} />
    </section>
  );
}
