import { useCallback, useId, useMemo, useSyncExternalStore } from 'react';
import { valueAtPath } from '../../../api/models/sheet';
import {
  EXCLUSIVE_NONE_VALUE,
  exclusiveValueIsOn,
  SheetExclusiveControl,
} from '../../../engine/exclusive_control';
import { SheetFieldControl } from '../../../engine/field_control';
import type { SheetField } from '../../../engine/field_grouping';
import { fieldDisplayName, lastSegment } from '../../../engine/field_grouping';
import { message, type MessageKey } from '../../../l10n/strings';
import { ChevronDownIcon } from '../../../ui/icons';
import { useNarrowViewport } from '../../inline_edit';
import { usePresetContext, usePresetLabel, usePresetValue } from '../preset_context';
import type { PresetFieldsPiece, PresetTextField } from './types';
import './compose.css';

type FieldsRow =
  | { readonly kind: 'field'; readonly field: SheetField }
  | { readonly kind: 'exclusive'; readonly id: string; readonly options: SheetField[] };

function parentPath(path: string): string {
  return path.slice(0, path.lastIndexOf('.'));
}

function useActiveChoices(conditions: readonly string[]): ReadonlySet<string> {
  const { store } = usePresetContext();
  const key = conditions.join('\u0000');
  const paths = useMemo(() => (key === '' ? [] : key.split('\u0000')), [key]);
  const subscribe = useCallback(
    (listener: () => void) => {
      const unsubscribes = paths.map((path) => store.subscribePath(path, listener));
      return () => {
        for (const unsubscribe of unsubscribes) {
          unsubscribe();
        }
      };
    },
    [store, paths],
  );
  const snapshot = useSyncExternalStore(subscribe, () =>
    paths
      .filter((path) => exclusiveValueIsOn(valueAtPath(store.getState().data, path)))
      .join('\u0000'),
  );
  return useMemo(() => new Set(snapshot === '' ? [] : snapshot.split('\u0000')), [snapshot]);
}

export function fieldsRows(
  paths: readonly string[],
  fields: ReadonlyMap<string, SheetField>,
): readonly FieldsRow[] {
  const rows: FieldsRow[] = [];
  const groups = new Map<string, SheetField[]>();
  for (const path of paths) {
    const field = fields.get(path);
    if (field === undefined) {
      continue;
    }
    const group = field.schema.exclusiveGroup;
    if (group === undefined || group === '') {
      rows.push({ kind: 'field', field });
      continue;
    }
    const id = `${parentPath(path)}#${group}`;
    const options = groups.get(id);
    if (options === undefined) {
      const created = [field];
      groups.set(id, created);
      rows.push({ kind: 'exclusive', id: group, options: created });
    } else {
      options.push(field);
    }
  }
  return rows;
}

function FieldRow({
  field,
  multiline = false,
}: {
  readonly field: SheetField;
  readonly multiline?: boolean;
}) {
  const { store, editing } = usePresetContext();
  const value = usePresetValue(field.path);
  const labelId = useId();

  return (
    <li
      className={`lg-compose-fields__row${multiline ? ' lg-compose-fields__row--wide' : ''}${
        field.schema.isEditable ? '' : ' lg-compose-fields__row--derived'
      }`}
      data-field-path={field.path}
    >
      <span className="lg-compose-fields__label" id={labelId}>
        {fieldDisplayName(lastSegment(field.path), field.schema)}
      </span>
      <span className="lg-compose-fields__control">
        <SheetFieldControl
          path={field.path}
          schema={field.schema}
          value={value}
          labelId={labelId}
          multiline={multiline}
          readsAsText={!editing}
          onChanged={editing ? (next) => store.setPath(field.path, next) : undefined}
        />
      </span>
    </li>
  );
}

function ExclusiveRow({
  id,
  options,
}: {
  readonly id: string;
  readonly options: readonly SheetField[];
}) {
  const { store, editing } = usePresetContext();
  const controlId = useId();
  const paths = options.map((option) => option.path);
  const pathsKey = paths.join('\u0000');
  const subscribe = useCallback(
    (listener: () => void) => {
      const unsubscribes = pathsKey
        .split('\u0000')
        .map((path) => store.subscribePath(path, listener));
      return () => {
        for (const unsubscribe of unsubscribes) {
          unsubscribe();
        }
      };
    },
    [store, pathsKey],
  );
  const selected = useSyncExternalStore(subscribe, () =>
    paths.find((path) => exclusiveValueIsOn(valueAtPath(store.getState().data, path))),
  );
  const label = options[0]?.schema.label;
  return (
    <li className="lg-compose-fields__row" data-field-path={paths.join(' ')}>
      <label className="lg-compose-fields__label" htmlFor={controlId}>
        {label}
      </label>
      <span className="lg-compose-fields__control">
        <SheetExclusiveControl
          group={{ id, options }}
          label={label}
          selectedPath={selected}
          controlId={controlId}
          onSelect={
            editing
              ? (next) => store.setExclusive(next === EXCLUSIVE_NONE_VALUE ? null : next, paths)
              : undefined
          }
        />
      </span>
    </li>
  );
}

function SummaryValue({ path }: { readonly path: string }) {
  const label = usePresetLabel(path);
  const value = usePresetValue(path);

  return (
    <span className="lg-compose-fields__summary">
      {label}{' '}
      <strong>
        {typeof value === 'number' || typeof value === 'string'
          ? value
          : message('sheet.play.noValue')}
      </strong>
    </span>
  );
}

interface FieldsRun {
  readonly group: MessageKey | undefined;
  readonly entries: PresetTextField[];
}

function fieldRuns(entries: readonly PresetTextField[]): readonly FieldsRun[] {
  const runs: FieldsRun[] = [];
  for (const entry of entries) {
    const last = runs.at(-1);
    if (last !== undefined && last.group === entry.group) {
      last.entries.push(entry);
    } else {
      runs.push({ group: entry.group, entries: [entry] });
    }
  }
  return runs;
}

function FieldsBody({
  entries,
  fields,
}: {
  readonly entries: readonly PresetTextField[];
  readonly fields: ReadonlyMap<string, SheetField>;
}) {
  const wide = entries.flatMap((entry) => {
    const field = entry.multiline === true ? fields.get(entry.path) : undefined;
    return field === undefined ? [] : [field];
  });
  const rows = fieldsRows(
    entries.filter((entry) => entry.multiline !== true).map((entry) => entry.path),
    fields,
  );
  return (
    <>
      {rows.length === 0 ? null : (
        <ul className="lg-compose-fields__list">
          {rows.map((row) =>
            row.kind === 'field' ? (
              <FieldRow key={row.field.path} field={row.field} />
            ) : (
              <ExclusiveRow key={row.options[0]?.path} id={row.id} options={row.options} />
            ),
          )}
        </ul>
      )}
      {wide.length === 0 ? null : (
        <ul className="lg-compose-fields__wide">
          {wide.map((field) => (
            <FieldRow key={field.path} field={field} multiline />
          ))}
        </ul>
      )}
    </>
  );
}

function hasVisibleField(
  entries: readonly PresetTextField[],
  fields: ReadonlyMap<string, SheetField>,
): boolean {
  return entries.some((entry) => fields.has(entry.path));
}

export function FieldsGroup({ piece }: { readonly piece: PresetFieldsPiece }) {
  const { fields, groupHeadingLevel } = usePresetContext();
  const narrow = useNarrowViewport();
  const conditions = useMemo(
    () => [...new Set(piece.fields.flatMap((entry) => entry.showWhen ?? []))],
    [piece.fields],
  );
  const activeChoices = useActiveChoices(conditions);
  const visible = piece.fields.filter(
    (entry) =>
      entry.showWhen === undefined || entry.showWhen.some((path) => activeChoices.has(path)),
  );
  const runs = fieldRuns(visible).filter((run) => hasVisibleField(run.entries, fields));

  if (runs.length === 0) {
    return null;
  }

  const Subtitle = groupHeadingLevel === 3 ? 'h4' : 'h3';
  const list = runs.map((run, index) =>
    run.group === undefined ? (
      <FieldsBody key={`run-${index}`} entries={run.entries} fields={fields} />
    ) : (
      <section key={`run-${index}`} className="lg-compose-fields__subgroup">
        <Subtitle className="lg-compose-fields__subtitle">{message(run.group)}</Subtitle>
        <FieldsBody entries={run.entries} fields={fields} />
      </section>
    ),
  );

  if (piece.bare === true) {
    return (
      <div
        className="lg-compose-fields lg-compose-fields--bare"
        role="group"
        aria-label={message(piece.title)}
        data-testid={`compose-fields-${piece.key}`}
      >
        {list}
      </div>
    );
  }

  return (
    <details
      className={`lg-compose-fields lg-compose-fields--disclosure${
        piece.balancedLabels === true ? ' lg-compose-fields--balanced' : ''
      }`}
      data-testid={`compose-fields-${piece.key}`}
      open={piece.openWide === true ? !narrow : piece.open}
    >
      <summary className="lg-compose-fields__toggle">
        <ChevronDownIcon className="lg-compose-fields__chevron" />
        <span className="lg-compose-fields__title">{message(piece.title)}</span>
        {piece.summary === undefined ? null : <SummaryValue path={piece.summary} />}
      </summary>
      {list}
    </details>
  );
}
