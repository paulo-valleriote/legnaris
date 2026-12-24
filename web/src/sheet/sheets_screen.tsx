import { useMemo, useRef, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { AdSlot } from '../ads/ad_slot';
import { PendingGenerationNotice } from '../generate/pending_generation_notice';
import { UpgradeDialog } from '../generate/upgrade_dialog';
import { ImportSheetDialog } from '../catalog/import_sheet_dialog';
import { SRD_PATH } from '../app/routes';
import { useQueries, useQueryClient } from '@tanstack/react-query';
import type { Sheet } from '../api/models/sheet';
import { SHEET_KINDS } from '../api/models/plan';
import type { SheetKind } from '../api/models/plan';
import { failureCopy } from '../api/error_mapper';
import { useApiClient, useSheetStore } from '../app/providers';
import { evictSheet } from '../library/sheet_library';
import { message, messageWith } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';
import { Button } from '../ui/button';
import { TrashIcon } from '../ui/icons';
import { Dialog } from '../ui/dialog';
import { PageHeader } from '../ui/page_header';
import { EmptyState, ErrorState, LoadingState } from '../ui/state';
import { NewSheetDialog } from './new_sheet_dialog';
import './sheet.css';
import './sheets.css';

const NEW_SHEET_PARAM = 'new';

const GROUP_TITLES: Readonly<Record<SheetKind, MessageKey>> = {
  character: 'sheet.ownCharacters',
  npc: 'sheet.ownNpcs',
  enemy: 'sheet.ownEnemies',
};

interface DeleteDialogProps {
  readonly sheet: Sheet;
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
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const newSheetOpen = searchParams.get(NEW_SHEET_PARAM) === '1';
  const [importOpen, setImportOpen] = useState(false);
  const [upgradeOpen, setUpgradeOpen] = useState(false);
  const [pendingDelete, setPendingDelete] = useState<Sheet | undefined>(undefined);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState<string | undefined>(undefined);

  const queries = useQueries({
    queries: SHEET_KINDS.map((kind) => ({
      queryKey: ['ownedSheets', kind],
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
  const total = groups.reduce((count, group) => count + group.sheets.length, 0);
  const loading = queries.some((query) => query.isPending);
  const failure = queries.find((query) => query.isError);

  const remove = async (sheet: Sheet) => {
    setDeleting(true);
    setDeleteError(undefined);
    try {
      await client.deleteSheet(sheet.id);
      await evictSheet(store, sheet.id);
      setPendingDelete(undefined);
      setDeleteError(undefined);
      void queryClient.invalidateQueries({ queryKey: ['ownedSheets'] });
    } catch (error) {
      setDeleteError(failureCopy(error));
    } finally {
      setDeleting(false);
    }
  };

  const openNewSheet = () => {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      next.set(NEW_SHEET_PARAM, '1');
      return next;
    });
  };

  const closeNewSheet = () => {
    setSearchParams(
      (current) => {
        const next = new URLSearchParams(current);
        next.delete(NEW_SHEET_PARAM);
        return next;
      },
      { replace: true },
    );
  };

  const newSheetButton = (variant: 'primary' | 'secondary') => (
    <Button variant={variant} label={message('sheets.newSheet')} onClick={openNewSheet} />
  );

  return (
    <section
      className="lg-sheet"
      aria-label={message('sheet.ownListTitle')}
      data-testid="sheets-screen"
    >
      <PageHeader
        title={message('sheet.ownListTitle')}
        actions={
          <>
            <Button
              variant="secondary"
              label={message('catalog.import')}
              onClick={() => setImportOpen(true)}
            />
            {newSheetButton('primary')}
          </>
        }
      />
      <PendingGenerationNotice />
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
      {!loading && failure === undefined && total === 0 ? (
        <div data-testid="sheets-empty">
          <EmptyState
            message={message('sheet.ownListEmpty')}
            action={newSheetButton('secondary')}
          />
        </div>
      ) : null}
      {!loading && failure === undefined && total > 0 ? (
        <div className="lg-sheets__groups">
          {groups.map((group) => (
            <section
              key={group.kind}
              className="lg-sheets__group"
              aria-labelledby={`sheets-${group.kind}`}
            >
              <h2 className="lg-sheets__group-title" id={`sheets-${group.kind}`}>
                {message(GROUP_TITLES[group.kind])}
              </h2>
              <ul className="lg-sheets__list">
                {group.sheets.map((sheet) => (
                  <li className="lg-sheets__row" key={sheet.id}>
                    <Button
                      variant="row"
                      className="lg-sheets__open"
                      label={sheet.name}
                      onClick={() => navigate(`/sheets/${encodeURIComponent(sheet.id)}`)}
                    />
                    <Button
                      className="lg-sheets__delete"
                      variant="ghost"
                      size="sm"
                      icon={<TrashIcon />}
                      onClick={() => {
                        setDeleteError(undefined);
                        setPendingDelete(sheet);
                      }}
                    >
                      <span className="lg-visually-hidden">
                        {messageWith('sheet.ownDeleteLabel', { name: sheet.name })}
                      </span>
                    </Button>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </div>
      ) : null}
      <AdSlot surface="catalog" />
      <footer className="lg-sheets__footer" aria-label={message('landing.footerLabel')}>
        <Link className="lg-sheets__footer-link" to={SRD_PATH}>
          {message('landing.footer.srd')}
        </Link>
      </footer>
      {newSheetOpen ? <NewSheetDialog onClose={closeNewSheet} /> : null}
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
