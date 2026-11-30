import { useMemo, useRef, useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import { LANDING_PATH } from '../app/routes';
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
import './sheet.css';
import './your_sheet.css';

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
      <p className="lg-yoursheet__name">{sheet.name}</p>
    </Dialog>
  );
}

export function YourSheetScreen() {
  const client = useApiClient();
  const store = useSheetStore();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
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

  if (!loading && failure === undefined && total === 1) {
    const only = groups[0]?.sheets[0];
    return only === undefined ? null : (
      <Navigate to={`/sheets/${encodeURIComponent(only.id)}`} replace />
    );
  }

  return (
    <section
      className="lg-sheet"
      aria-label={message('sheet.ownListTitle')}
      data-testid="your-sheet-screen"
    >
      <PageHeader title={message('sheet.ownListTitle')} />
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
        <div data-testid="your-sheet-empty">
          <EmptyState
            message={message('sheet.ownListEmpty')}
            action={
              <Button variant="secondary" label={message('sheet.ownGoCatalog')} to={LANDING_PATH} />
            }
          />
        </div>
      ) : null}
      {!loading && failure === undefined && total > 0 ? (
        <div className="lg-yoursheet__groups">
          {groups.map((group) => (
            <section
              key={group.kind}
              className="lg-yoursheet__group"
              aria-labelledby={`your-sheet-${group.kind}`}
            >
              <h2 className="lg-yoursheet__group-title" id={`your-sheet-${group.kind}`}>
                {message(GROUP_TITLES[group.kind])}
              </h2>
              <ul className="lg-yoursheet__list">
                {group.sheets.map((sheet) => (
                  <li className="lg-yoursheet__row" key={sheet.id}>
                    <Button
                      variant="row"
                      className="lg-yoursheet__open"
                      label={sheet.name}
                      onClick={() => navigate(`/sheets/${encodeURIComponent(sheet.id)}`)}
                    />
                    <Button
                      className="lg-yoursheet__delete"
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
