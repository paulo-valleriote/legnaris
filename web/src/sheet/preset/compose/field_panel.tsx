import { useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { valueAtPath } from '../../../api/models/sheet';
import { fieldDisplayName, lastSegment } from '../../../engine/field_grouping';
import { message, messageWith } from '../../../l10n/strings';
import { Button } from '../../../ui/button';
import { Dialog } from '../../../ui/dialog';
import { boundsCopy, boundsViolation, fieldBounds } from '../../field_bounds';
import { isUnreadable } from '../../inline_edit';
import { usePresetContext } from '../preset_context';

export interface FieldPanelProps {
  readonly title: string;
  readonly paths: readonly string[];
  readonly focusPath?: string;
  readonly onClose: () => void;
}

export function FieldPanel({ title, paths, focusPath, onClose }: FieldPanelProps) {
  const { store, fields } = usePresetContext();
  const idPrefix = useId();
  const focusRef = useRef<HTMLInputElement>(null);
  const [initial] = useState(() =>
    Object.fromEntries(
      paths.map((path) => {
        const value = valueAtPath(store.getState().data, path);
        return [path, value === undefined || value === null ? '' : String(value)];
      }),
    ),
  );
  const [drafts, setDrafts] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});

  const labelOf = (path: string) => fieldDisplayName(lastSegment(path), fields.get(path)?.schema);

  const errorOf = (path: string, text: string): string | undefined => {
    const schema = fields.get(path)?.schema;
    if (schema?.type !== 'number' || text === '') {
      return undefined;
    }
    if (isUnreadable(text)) {
      return messageWith('sheet.number.notNumber', { label: labelOf(path) });
    }
    const bounds = fieldBounds(schema);
    const violation = boundsViolation(Number(text), bounds);
    return violation === undefined || bounds === undefined
      ? undefined
      : boundsCopy(labelOf(path), bounds, violation);
  };

  const finish = () => {
    const changed = paths.filter((path) => drafts[path] !== initial[path]);
    const found = Object.fromEntries(
      changed.flatMap((path) => {
        const error = errorOf(path, (drafts[path] ?? '').trim());
        return error === undefined ? [] : [[path, error]];
      }),
    );
    setErrors(found);
    if (Object.keys(found).length > 0) {
      return;
    }
    for (const path of changed) {
      const text = (drafts[path] ?? '').trim();
      const numeric = fields.get(path)?.schema.type === 'number';
      if (!numeric) {
        store.setPath(path, text);
      } else if (text !== '') {
        store.setPath(path, Number(text));
      }
    }
    onClose();
  };

  return createPortal(
    <Dialog
      open
      title={title}
      placement="bottom"
      closeLabel={message('common.close')}
      onClose={onClose}
      initialFocusRef={focusRef}
      className="lg-inline-edit__sheet"
      actions={
        <>
          <Button variant="secondary" label={message('common.cancel')} onClick={onClose} />
          <Button variant="primary" label={message('arrange.done')} onClick={finish} />
        </>
      }
    >
      <div className="lg-compose-panel">
        {paths.map((path, index) => {
          const schema = fields.get(path)?.schema;
          const numeric = schema?.type === 'number';
          const inputId = `${idPrefix}-${index}`;
          const error = errors[path];
          return (
            <div key={path} className="lg-compose-panel__field">
              <label className="lg-compose-identity__label" htmlFor={inputId}>
                {labelOf(path)}
              </label>
              <input
                id={inputId}
                ref={path === (focusPath ?? paths[0]) ? focusRef : undefined}
                className="lg-inline-edit lg-inline-edit--sheet-input"
                type="text"
                inputMode={numeric ? 'numeric' : 'text'}
                maxLength={numeric ? undefined : schema?.maxLength}
                value={drafts[path]}
                aria-invalid={error === undefined ? undefined : true}
                aria-describedby={error === undefined ? undefined : `${inputId}-error`}
                onChange={(event) => setDrafts({ ...drafts, [path]: event.target.value })}
                onKeyDown={(event) => {
                  if (event.key === 'Enter') {
                    event.preventDefault();
                    finish();
                  }
                }}
              />
              {error === undefined ? null : (
                <span className="lg-field__error" id={`${inputId}-error`} role="alert">
                  {error}
                </span>
              )}
            </div>
          );
        })}
      </div>
    </Dialog>,
    document.body,
  );
}
