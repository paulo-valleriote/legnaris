import { useRef, useState } from 'react';
import type { ChangeEvent } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from 'react-router-dom';
import { DomainFailure } from '../api/errors';
import type { Sheet } from '../api/models/sheet';
import { PLANS_PATH } from '../app/routes';
import { useApiClient } from '../app/providers';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Notice } from '../ui/notice';
import { seedCreatedSheet, PLAN_QUERY_KEY } from './queries';
import type { ImportFailure } from './import_sheet';
import { importFailure, importSizeLabel, IMPORT_MAX_BYTES } from './import_sheet';
import './import_sheet.css';

export interface ImportSheetDialogProps {
  readonly onClose: () => void;
}

interface PickedFile {
  readonly name: string;
  readonly size: number;
  readonly text: string;
}

function isJsonName(name: string): boolean {
  return name.toLowerCase().endsWith('.json');
}

export function ImportSheetDialog({ onClose }: ImportSheetDialogProps) {
  const client = useApiClient();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const inputRef = useRef<HTMLInputElement>(null);
  const openRef = useRef<HTMLButtonElement>(null);
  const [picked, setPicked] = useState<PickedFile | undefined>(undefined);
  const [failure, setFailure] = useState<ImportFailure | undefined>(undefined);
  const [reading, setReading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [imported, setImported] = useState<Sheet | undefined>(undefined);

  const pick = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = '';
    setFailure(undefined);
    setPicked(undefined);

    if (file === undefined) {
      return;
    }

    if (!isJsonName(file.name)) {
      setFailure({ copy: message('import.notJsonFile') });
      return;
    }

    if (file.size > IMPORT_MAX_BYTES) {
      setFailure({ copy: message('import.tooBig') });
      return;
    }

    setReading(true);
    void file
      .text()
      .then((text) => {
        try {
          JSON.parse(text);
        } catch {
          setFailure({ copy: message('import.notJson') });
          return;
        }
        setPicked({ name: file.name, size: file.size, text });
      })
      .catch(() => {
        setFailure({ copy: message('import.fileUnreadable') });
      })
      .finally(() => setReading(false));
  };

  const submit = () => {
    if (picked === undefined || submitting || reading) {
      return;
    }

    setSubmitting(true);
    setFailure(undefined);

    void client
      .importSheet(picked.text)
      .then((sheet) => {
        seedCreatedSheet(queryClient, sheet);
        void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
        setSubmitting(false);
        setImported(sheet);
      })
      .catch((cause: unknown) => {
        setSubmitting(false);
        if (cause instanceof DomainFailure && cause.code === 'SHEET_LIMIT_REACHED') {
          void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
        }
        setFailure(importFailure(cause));
      });
  };

  const busy = submitting || reading;
  const close = () => {
    if (!busy) {
      onClose();
    }
  };

  if (imported !== undefined) {
    return (
      <Dialog
        open
        title={message('import.importedTitle')}
        onClose={onClose}
        closeLabel={message('common.close')}
        initialFocusRef={openRef}
        actions={
          <>
            <Button
              variant="secondary"
              label={message('import.goToSheets')}
              onClick={() => {
                onClose();
                navigate('/your-sheet');
              }}
            />
            <Button
              ref={openRef}
              variant="primary"
              label={message('import.openSheet')}
              onClick={() => {
                onClose();
                navigate(`/sheets/${encodeURIComponent(imported.id)}`);
              }}
            />
          </>
        }
      >
        <Notice tone="success" live="polite">
          {messageWith('import.importedBody', { name: imported.name })}
        </Notice>
      </Dialog>
    );
  }

  return (
    <Dialog
      open
      title={message('import.title')}
      description={message('import.body')}
      onClose={close}
      closeLabel={message('common.close')}
      initialFocusRef={inputRef}
      actions={
        <>
          <Button
            variant="secondary"
            label={message('common.cancel')}
            disabled={submitting}
            onClick={onClose}
          />
          <Button
            variant="primary"
            label={submitting ? message('import.submitting') : message('import.submit')}
            loading={submitting}
            disabled={picked === undefined || busy}
            onClick={submit}
          />
        </>
      }
    >
      <div className="lg-import">
        <label className="lg-import__label" htmlFor="import-file">
          {message('import.fileLabel')}
        </label>
        <input
          id="import-file"
          ref={inputRef}
          className="lg-import__file"
          type="file"
          accept=".json,application/json"
          onChange={pick}
          aria-describedby={picked === undefined ? undefined : 'import-selected'}
        />
        {picked === undefined ? null : (
          <p className="lg-import__selected" id="import-selected" data-testid="import-selected">
            {messageWith('import.selected', {
              name: picked.name,
              size: importSizeLabel(picked.size),
            })}
          </p>
        )}
        {failure === undefined ? null : (
          <div className="lg-import__failure" role="alert" data-testid="import-error">
            <p className="lg-import__error">{failure.copy}</p>
            {failure.field === undefined ? null : (
              <p className="lg-import__field" data-testid="import-field">
                {failure.field}
              </p>
            )}
            {failure.limit === false || failure.limit === undefined ? null : (
              <Link className="lg-notice__link" to={PLANS_PATH}>
                {message('common.seePlans')}
              </Link>
            )}
          </div>
        )}
      </div>
    </Dialog>
  );
}
