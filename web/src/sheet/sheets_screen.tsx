import { useMemo, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { AdSlot } from '../ads/ad_slot';
import { PendingGenerationNotice } from '../generate/pending_generation_notice';
import { UpgradeDialog } from '../generate/upgrade_dialog';
import { ImportSheetDialog } from '../catalog/import_sheet_dialog';
import { DEMO_PATH, SRD_PATH } from '../app/routes';
import { useQueries, useQueryClient } from '@tanstack/react-query';
import type { OwnedSheet } from '../api/models/sheet';
import { SHEET_KINDS } from '../api/models/plan';
import type { SheetKind, SheetUsage } from '../api/models/plan';
import { failureCopy } from '../api/error_mapper';
import { useApiClient, useSheetStore } from '../app/providers';
import { evictSheet } from '../library/sheet_library';
import {
  OWNED_SHEETS_QUERY_KEY,
  PLAN_QUERY_KEY,
  ownedSheetsKey,
  usePlanUsage,
  useCatalog,
  useTemplateDetails,
} from '../catalog/queries';
import { message, messageWith } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';
import { Button } from '../ui/button';
import { ChevronRightIcon } from '../ui/icons';
import { Dialog } from '../ui/dialog';
import { PageHeader } from '../ui/page_header';
import { ErrorState, LoadingState } from '../ui/state';
import { NewSheetDialog } from './new_sheet_dialog';
import { SheetMoreMenu } from '../ui/sheet_more_menu';
import { StartCard } from './start_card';
import './sheet.css';
import './sheets.css';

const NEW_SHEET_PARAM = 'new';

const GROUP_TITLES: Readonly<Record<SheetKind, MessageKey>> = {
  character: 'sheet.ownCharacters',
  npc: 'sheet.ownNpcs',
  enemy: 'sheet.ownEnemies',
};

function countCopy(usage: SheetUsage | undefined): string | undefined {
  if (usage === undefined) {
    return undefined;
  }
  if (usage.limit > 0) {
    return messageWith('account.usageCount', { used: usage.used, limit: usage.limit });
  }
  return usage.used === 1
    ? message('sheets.countPlainOne')
    : messageWith('sheets.countPlain', { count: usage.used });
}

function rowMeta(templateName: string, summary: string | undefined): string {
  const trimmed = summary?.trim() ?? '';
  return trimmed === ''
    ? templateName
    : `${templateName}${message('catalog.templateNoticeSeparator')}${trimmed}`;
}

function editedOn(updatedAt: string): string {
  const date = new Date(updatedAt);
  if (Number.isNaN(date.getTime())) {
    return updatedAt;
  }
  return new Intl.DateTimeFormat('en', {
    month: 'short',
    day: 'numeric',
    year: date.getFullYear() === new Date().getFullYear() ? undefined : 'numeric',
  }).format(date);
}

function RowMenu({ sheet, onDelete }: { sheet: OwnedSheet; onDelete: () => void }) {
  return (
    <SheetMoreMenu
      label={messageWith('sheets.moreFor', { name: sheet.name })}
      busy={false}
      actions={[
        { id: 'delete', label: message('sheet.ownDelete'), disabled: false, onSelect: onDelete },
      ]}
    />
  );
}

interface DeleteDialogProps {
  readonly sheet: OwnedSheet;
  readonly pending: boolean;
  readonly failure: string | undefined;
  readonly onCancel: () => void;
  readonly onConfirm: () => void;
}

function DeleteDialog({ sheet, pending, failure, onCancel, onConfirm }: DeleteDialogProps) {
  const cancelRef = useRef<HTMLButtonElement>(null);

  return (
    <Dialog
      open
      tone="danger"
      title={message('sheet.ownDeleteTitle')}
      description={message('sheet.ownDeleteMessage')}
      onClose={onCancel}
      initialFocusRef={cancelRef}
      error={failure}
      actions={
        <>
          <Button
            ref={cancelRef}
            variant="secondary"
            size="md"
            label={message('sheet.ownCancel')}
            disabled={pending}
            onClick={onCancel}
          />
          <Button
            variant="danger"
            size="md"
            label={message('sheet.ownDeleteConfirm')}
            loading={pending}
            onClick={onConfirm}
          />
        </>
      }
    >
      <p className="lg-sheets__name">{sheet.name}</p>
    </Dialog>
  );
}

export function SheetsScreen() {
  const client = useApiClient();
  const store = useSheetStore();
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const newSheetOpen = searchParams.get(NEW_SHEET_PARAM) === '1';
  const [importOpen, setImportOpen] = useState(false);
  const [startName, setStartName] = useState<string | undefined>(undefined);
  const [upgradeOpen, setUpgradeOpen] = useState(false);
  const [pendingDelete, setPendingDelete] = useState<OwnedSheet | undefined>(undefined);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState<string | undefined>(undefined);

  const queries = useQueries({
    queries: SHEET_KINDS.map((kind) => ({
      queryKey: ownedSheetsKey(kind),
      queryFn: () => client.listOwnedSheets(kind),
    })),
  });

  const groups = useMemo(
    () =>
      SHEET_KINDS.map((kind, index) => ({
        kind,
        sheets: queries[index]?.data ?? [],
      })).filter((group) => group.sheets.length > 0),
    [queries],
  );
  const plan = usePlanUsage();
  const planSheets = plan.isSuccess ? plan.data.sheets : undefined;
  const catalog = useCatalog();
  const catalogNames = useMemo(
    () => new Map((catalog.data ?? []).map((template) => [template.id, template.name])),
    [catalog.data],
  );
  const unknownTemplateIds = useMemo(() => {
    if (!catalog.isSuccess && !catalog.isError) {
      return [];
    }
    const ids = new Set<string>();
    for (const group of groups) {
      for (const sheet of group.sheets) {
        if (!catalogNames.has(sheet.templateId)) {
          ids.add(sheet.templateId);
        }
      }
    }
    return [...ids].sort();
  }, [groups, catalogNames, catalog.isSuccess, catalog.isError]);
  const unknownTemplates = useTemplateDetails(unknownTemplateIds);
  const templateNames = useMemo(() => {
    const names = new Map(catalogNames);
    unknownTemplateIds.forEach((id, index) => {
      const name = unknownTemplates[index]?.data?.name;
      if (name !== undefined) {
        names.set(id, name);
      }
    });
    return names;
  }, [catalogNames, unknownTemplateIds, unknownTemplates]);
  const total = groups.reduce((count, group) => count + group.sheets.length, 0);
  const loading = queries.some((query) => query.isPending);
  const failure = queries.find((query) => query.isError);

  const remove = async (sheet: OwnedSheet) => {
    setDeleting(true);
    setDeleteError(undefined);
    try {
      await client.deleteSheet(sheet.id);
      await evictSheet(store, sheet.id);
      setPendingDelete(undefined);
      void queryClient.invalidateQueries({ queryKey: OWNED_SHEETS_QUERY_KEY });
      void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
    } catch (error) {
      setDeleteError(failureCopy(error));
    } finally {
      setDeleting(false);
    }
  };

  const loaded = !loading && failure === undefined;
  const empty = loaded && total === 0;
  const lastCharacter = groups.find((group) => group.kind === 'character')?.sheets[0];

  const askDelete = (sheet: OwnedSheet) => {
    setDeleteError(undefined);
    setPendingDelete(sheet);
  };

  const metaOf = (sheet: OwnedSheet) =>
    rowMeta(templateNames.get(sheet.templateId) ?? sheet.templateId, sheet.summary);

  const importButton = (
    <Button
      variant="ghost"
      className="lg-sheets__import"
      label={message('catalog.import')}
      onClick={() => setImportOpen(true)}
    />
  );

  const openNewSheet = () => {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      next.set(NEW_SHEET_PARAM, '1');
      return next;
    });
  };

  const closeNewSheet = () => {
    setStartName(undefined);
    setSearchParams(
      (current) => {
        const next = new URLSearchParams(current);
        next.delete(NEW_SHEET_PARAM);
        return next;
      },
      { replace: true },
    );
  };

  return (
    <section
      className="lg-sheet lg-sheets"
      aria-label={message('sheet.ownListTitle')}
      data-testid="sheets-screen"
    >
      <PageHeader
        title={message('sheet.ownListTitle')}
        className={empty ? 'lg-visually-hidden' : undefined}
        actions={
          loading || empty ? undefined : (
            <Button variant="secondary" label={message('sheets.newSheet')} onClick={openNewSheet} />
          )
        }
      />
      <div className="lg-sheets__notice">
        <PendingGenerationNotice />
      </div>
      {loading ? <LoadingState label={message('sheet.ownListLoading')} /> : null}
      {!loading && failure !== undefined ? (
        <ErrorState
          message={failureCopy(failure.error)}
          onRetry={() => {
            for (const query of queries) {
              void query.refetch();
            }
          }}
        />
      ) : null}
      {empty ? (
        <div className="lg-sheets__empty" data-testid="sheets-empty">
          <StartCard
            onChangeTemplate={(name) => {
              setStartName(name);
              openNewSheet();
            }}
            onOpenNewSheet={openNewSheet}
          />
          <div className="lg-sheets__links">
            {importButton}
            <Link className="lg-sheets__link" to={DEMO_PATH}>
              {message('sheets.startDemo')}
            </Link>
          </div>
        </div>
      ) : null}
      {!loading && failure !== undefined ? (
        <div className="lg-sheets__links lg-sheets__links--center">{importButton}</div>
      ) : null}
      {loaded && total > 0 ? (
        <div className="lg-sheets__groups">
          {lastCharacter === undefined ? null : (
            <section
              className="lg-sheets__card lg-sheets__resume"
              aria-label={message('sheets.lastEditedLabel')}
            >
              <div className="lg-sheets__resume-head">
                <span className="lg-sheets__meta">
                  {messageWith('sheets.lastEdited', { date: editedOn(lastCharacter.updatedAt) })}
                </span>
                <RowMenu sheet={lastCharacter} onDelete={() => askDelete(lastCharacter)} />
              </div>
              <div className="lg-sheets__text">
                <span className="lg-sheets__card-title">{lastCharacter.name}</span>
                <span className="lg-sheets__meta">{metaOf(lastCharacter)}</span>
                {groups.some((g) => g.kind === 'character' && g.sheets.length > 1) ||
                countCopy(planSheets?.character) === undefined ? null : (
                  <span className="lg-sheets__count">{countCopy(planSheets?.character)}</span>
                )}
              </div>
              <Button
                className="lg-sheets__resume-open"
                name={messageWith('sheets.openNamed', { name: lastCharacter.name })}
                to={`/sheets/${encodeURIComponent(lastCharacter.id)}`}
              >
                {message('sheet.ownOpen')}
              </Button>
            </section>
          )}
          {groups.map((group) => {
            const listed = group.sheets.filter((sheet) => sheet !== lastCharacter);
            if (listed.length === 0) {
              return null;
            }
            return (
              <section
                key={group.kind}
                className="lg-sheets__group"
                aria-labelledby={`sheets-${group.kind}`}
              >
                <div className="lg-sheets__group-head">
                  <h2 className="lg-sheets__group-title" id={`sheets-${group.kind}`}>
                    {message(GROUP_TITLES[group.kind])}
                  </h2>
                  {countCopy(planSheets?.[group.kind]) === undefined ? null : (
                    <span className="lg-sheets__count">{countCopy(planSheets?.[group.kind])}</span>
                  )}
                </div>
                <ul className="lg-sheets__list">
                  {listed.map((sheet) => (
                    <li className="lg-sheets__row" key={sheet.id}>
                      <Button
                        variant="row"
                        className="lg-sheets__open"
                        label={sheet.name}
                        to={`/sheets/${encodeURIComponent(sheet.id)}`}
                        trailingIcon={<ChevronRightIcon />}
                      >
                        <span className="lg-sheets__text">
                          <span className="lg-sheets__name">{sheet.name}</span>
                          <span className="lg-sheets__meta">{metaOf(sheet)}</span>
                        </span>
                      </Button>
                      <div className="lg-sheets__menu">
                        <RowMenu sheet={sheet} onDelete={() => askDelete(sheet)} />
                      </div>
                    </li>
                  ))}
                </ul>
              </section>
            );
          })}
          <div className="lg-sheets__links lg-sheets__links--center">{importButton}</div>
        </div>
      ) : null}
      <AdSlot surface="catalog" />
      <footer className="lg-sheets__footer" aria-label={message('landing.footerLabel')}>
        <Link className="lg-sheets__footer-link" to={SRD_PATH}>
          {message('landing.footer.srd')}
        </Link>
      </footer>
      {newSheetOpen ? (
        <NewSheetDialog
          onClose={closeNewSheet}
          characterOnly={startName !== undefined}
          initialName={startName}
        />
      ) : null}
      {importOpen ? (
        <ImportSheetDialog
          onClose={() => setImportOpen(false)}
          onLimitReached={() => {
            setImportOpen(false);
            setUpgradeOpen(true);
          }}
        />
      ) : null}
      <UpgradeDialog open={upgradeOpen} focus="sheets" onClose={() => setUpgradeOpen(false)} />
      {pendingDelete !== undefined ? (
        <DeleteDialog
          sheet={pendingDelete}
          pending={deleting}
          failure={deleteError}
          onCancel={() => {
            if (!deleting) {
              setPendingDelete(undefined);
              setDeleteError(undefined);
            }
          }}
          onConfirm={() => void remove(pendingDelete)}
        />
      ) : null}
    </section>
  );
}
