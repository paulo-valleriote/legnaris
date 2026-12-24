import { useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';
import type { FieldSchema } from '../api/models/template';
import { createPortal } from 'react-dom';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';

export const NARROW_QUERY = '(max-width: 40rem)';

function subscribeNarrow(listener: () => void): () => void {
  if (typeof window.matchMedia !== 'function') {
    return () => undefined;
  }
  const query = window.matchMedia(NARROW_QUERY);
  query.addEventListener('change', listener);
  return () => query.removeEventListener('change', listener);
}

function readNarrow(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia(NARROW_QUERY).matches;
}

export function useNarrowViewport(): boolean {
  return useSyncExternalStore(subscribeNarrow, readNarrow, () => false);
}

export interface InlineEditProps {
  readonly value: string;
  readonly label: string;
  readonly onCommit: (value: string) => void;
  readonly fallback?: string;
  readonly className?: string;
  readonly inputMode?: 'text' | 'numeric';
  readonly schema?: FieldSchema;
  readonly path?: string;
  readonly display?: ReactNode;
  readonly editLabel?: string;
  readonly locked?: boolean;
  readonly bare?: boolean;
  readonly invalid?: boolean;
  readonly describedBy?: string;
  readonly onRejectedChange?: (rejected: boolean) => void;
}

export function isUnreadable(raw: string): boolean {
  const text = raw.trim();
  return text !== '' && !Number.isFinite(Number(text));
}

export function nameWithVisibleText(name: string, visible: string): string {
  const text = visible.trim();
  if (text === '') {
    return name;
  }
  const escaped = text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  return new RegExp(`(^|[\\s,])${escaped}($|[\\s,])`).test(name) ? name : `${name}, ${text}`;
}

function isNumericInput(
  schema: FieldSchema | undefined,
  inputMode: 'text' | 'numeric' | undefined,
) {
  return schema?.type === 'number' || inputMode === 'numeric';
}

export function InlineEdit({
  value,
  label,
  onCommit,
  fallback,
  className,
  inputMode,
  schema,
  path,
  display,
  editLabel,
  locked = false,
  bare = false,
  invalid = false,
  describedBy,
  onRejectedChange,
}: InlineEditProps) {
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(value);
  const [rejected, setRejectedState] = useState(false);
  const [dialogNotice, setDialogNotice] = useState(false);
  const finished = useRef(false);
  const inputRef = useRef<HTMLInputElement>(null);
  const narrow = useNarrowViewport();
  const numeric = isNumericInput(schema, inputMode);

  useEffect(() => {
    if (editing) {
      inputRef.current?.focus();
    }
  }, [editing]);

  const setRejected = (next: boolean) => {
    setRejectedState(next);
    onRejectedChange?.(next);
  };

  const begin = () => {
    finished.current = false;
    setDialogNotice(false);
    setRejected(false);
    setDraft(value);
    setEditing(true);
  };

  const finish = (commit: boolean) => {
    if (finished.current) {
      return;
    }
    finished.current = true;
    const text = draft.trim();
    if (numeric && isUnreadable(draft)) {
      setRejected(true);
    } else if (commit && !(numeric && text === '')) {
      onCommit(text);
    }
    setEditing(false);
  };

  const classes = ['lg-inline-edit', className]
    .filter((entry): entry is string => !!entry)
    .join(' ');
  const shown =
    value.trim() === '' ? (fallback ?? messageWith('sheet.inlineAdd', { label })) : value;
  const sheetDraft = numeric ? draft.replace(/^\+/, '') : draft;

  if (locked) {
    return (
      <span className={`${classes} lg-inline-edit--locked`} data-edit-path={path}>
        {bare ? null : (
          <span className="lg-visually-hidden">{messageWith('sheet.lockedValue', { label })}</span>
        )}
        {display ?? (value.trim() === '' ? (fallback ?? message('sheet.play.noValue')) : value)}
      </span>
    );
  }

  if (editing && narrow) {
    return (
      <>
        <button
          type="button"
          className={classes}
          aria-label={nameWithVisibleText(editLabel ?? label, display === undefined ? shown : '')}
          aria-describedby={describedBy}
          data-edit-path={path}
          data-empty={value.trim() === '' && fallback === undefined ? '' : undefined}
          onClick={begin}
        >
          {display ?? shown}
        </button>
        {createPortal(
          <Dialog
            open
            title={label}
            placement="bottom"
            closeLabel={message('common.close')}
            onClose={() => finish(false)}
            initialFocusRef={inputRef}
            className="lg-inline-edit__sheet"
            actions={
              <>
                <Button
                  variant="secondary"
                  label={message('common.cancel')}
                  onClick={() => finish(false)}
                />
                <Button
                  variant="primary"
                  label={message('common.save')}
                  onClick={() => finish(true)}
                />
              </>
            }
          >
            <input
              ref={inputRef}
              className={`${classes} lg-inline-edit--sheet-input`}
              aria-label={label}
              aria-invalid={invalid ? true : undefined}
              aria-describedby={describedBy}
              data-edit-path={path}
              type="text"
              inputMode={numeric ? 'numeric' : 'text'}
              maxLength={numeric ? undefined : schema?.maxLength}
              value={sheetDraft}
              onChange={(event) => setDraft(event.target.value)}
              onBlur={() => {
                if (numeric && isUnreadable(draft)) {
                  setDialogNotice(true);
                }
              }}
              onKeyDown={(event) => {
                if (event.key === 'Enter') {
                  event.preventDefault();
                  finish(true);
                } else if (event.key === 'Escape') {
                  event.preventDefault();
                  finish(false);
                }
              }}
            />
            {dialogNotice ? (
              <span className="lg-field__error" role="alert">
                {messageWith('sheet.number.notNumber', { label })}
              </span>
            ) : null}
          </Dialog>,
          document.body,
        )}
      </>
    );
  }

  if (editing) {
    return (
      <input
        ref={inputRef}
        className={`${classes} lg-inline-edit--input`}
        aria-label={label}
        aria-invalid={invalid ? true : undefined}
        aria-describedby={describedBy}
        data-edit-path={path}
        inputMode={inputMode}
        maxLength={numeric ? undefined : schema?.maxLength}
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        onBlur={() => finish(true)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            event.preventDefault();
            finish(true);
          } else if (event.key === 'Escape') {
            event.preventDefault();
            finish(false);
          }
        }}
      />
    );
  }

  return (
    <>
      <button
        type="button"
        className={classes}
        aria-label={nameWithVisibleText(editLabel ?? label, display === undefined ? shown : '')}
        aria-describedby={describedBy}
        data-edit-path={path}
        data-empty={value.trim() === '' && fallback === undefined ? '' : undefined}
        onClick={begin}
      >
        {display ?? shown}
      </button>
      {rejected && onRejectedChange === undefined ? (
        <span className="lg-inline-edit__notice" role="alert">
          {messageWith('sheet.number.notNumber', { label })}
        </span>
      ) : null}
    </>
  );
}
