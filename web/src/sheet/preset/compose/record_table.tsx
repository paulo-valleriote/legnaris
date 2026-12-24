import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
  type CSSProperties,
} from 'react';
import { valueAtPath } from '../../../api/models/sheet';
import type { FieldNode, FieldSchema } from '../../../api/models/template';
import { EXCLUSIVE_NONE_VALUE, SheetExclusiveControl } from '../../../engine/exclusive_control';
import { SheetFieldControl } from '../../../engine/field_control';
import type { ListColumn, SheetList } from '../../../engine/field_grouping';
import {
  buildSections,
  fieldColumnAlign,
  fieldColumnName,
  lastSegment,
  sectionKeyOfRow,
} from '../../../engine/field_grouping';
import { listInfos, orderedRecords, recordRowKey } from '../../../engine/row_identity';
import { message, messageWith } from '../../../l10n/strings';
import { Button } from '../../../ui/button';
import { CheckIcon, ChevronDownIcon, CloseIcon, PlusIcon } from '../../../ui/icons';
import { DieIcon, dieShapeFor } from '../../die_icon';
import { useExpressionRoll } from '../../dice_row';
import { usePresetContext, usePresetValue } from '../preset_context';
import { numberValue, textValue } from '../values';
import { RollableValue } from '../rollable_value';
import type { PresetRecordTablePiece } from './types';
import { formatAttackModifier, parseDamageExpression } from './record_rolls';
import { GroupTitle } from './group_title';
import './compose.css';

function sheetList(
  fields: Readonly<Record<string, FieldNode>>,
  path: string,
): SheetList | undefined {
  for (const section of buildSections(fields)) {
    const found = section.lists.find((list) => list.path === path);
    if (found !== undefined) {
      return found;
    }
  }
  return undefined;
}

const SAVE_CELL = 'save';
const SAVE_GROUP = 'saveAbility';
const SAVE_DC = 'saveDC';
const SAVE_NONE = 'saveNone';
const FULL_ROW = 'full';
const SAVE_TRACK = 'minmax(7rem, 1fr)';

interface DisplayCell {
  readonly name: string;
  readonly column?: ListColumn;
  readonly track?: string;
  readonly slot?: number;
}

function matchesColumn(column: ListColumn, name: string): boolean {
  return column.kind === 'field'
    ? column.name === name
    : column.id === name || column.options.some((option) => option.name === name);
}

function displayCells(
  list: SheetList,
  piece: PresetRecordTablePiece,
  editing: boolean,
): readonly DisplayCell[] {
  const useEdit = editing && piece.editColumns !== undefined;
  const names = useEdit ? piece.editColumns : piece.columns;
  if (names === undefined) {
    return list.columns.map((column) => ({
      name: column.kind === 'field' ? column.name : column.id,
      column,
    }));
  }
  const tracks = useEdit ? undefined : piece.tracks;
  const slots = useEdit ? undefined : piece.slots;
  return names.flatMap((name, index) => {
    const track = tracks?.[index];
    const slot = slots?.[index];
    if (name === SAVE_CELL) {
      return [{ name, track, slot }];
    }
    const column = list.columns.find((entry) => matchesColumn(entry, name));
    return column === undefined ? [] : [{ name, column, track, slot }];
  });
}

function cellTrack(cell: DisplayCell): string {
  if (cell.name === SAVE_CELL) {
    return SAVE_TRACK;
  }
  return cell.column === undefined ? 'minmax(8.5rem, 1.25fr)' : columnTrack(cell.column);
}

function columnLabel(column: ListColumn): string {
  return column.kind === 'field'
    ? fieldColumnName(lastSegment(column.name), column.schema)
    : column.label;
}

function isSelected(value: unknown): boolean {
  return value === true || (typeof value === 'number' && value !== 0);
}

function useRecordIDs(listPath: string): readonly string[] {
  const { store } = usePresetContext();
  const serialized = useSyncExternalStore(store.subscribe, () =>
    orderedRecords(listPath, store.getState().data)
      .map((entry) => entry.id)
      .join(','),
  );
  return serialized === '' ? [] : serialized.split(',');
}

function usePresetValues(paths: readonly string[]): readonly unknown[] {
  const { store } = usePresetContext();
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
  const serialized = useSyncExternalStore(subscribe, () =>
    JSON.stringify(paths.map((path) => valueAtPath(store.getState().data, path))),
  );
  return JSON.parse(serialized) as readonly unknown[];
}

function cellClass(column: ListColumn): string {
  const numeric = column.kind === 'field' && fieldColumnAlign(column.schema) === 'right';
  const text = column.kind === 'field' && column.schema.type !== 'number' && !numeric;
  return `lg-compose-record__cell${numeric ? ' lg-compose-record__cell--number' : ''}${
    text ? ' lg-compose-record__cell--text' : ''
  }`;
}

function columnTrack(column: ListColumn): string {
  if (column.kind !== 'field') {
    return 'minmax(8.5rem, 1.25fr)';
  }
  return fieldColumnAlign(column.schema) === 'right' ? 'minmax(6.5rem, 1fr)' : 'minmax(0, 2fr)';
}

function recordTemplate(cells: readonly DisplayCell[]): CSSProperties {
  const tracks = cells
    .map((cell, index) => ({
      slot: cell.slot ?? index + 1,
      track: cell.track ?? cellTrack(cell),
      full: cell.track === FULL_ROW,
    }))
    .filter((entry) => !entry.full)
    .sort((a, b) => a.slot - b.slot)
    .map((entry) => entry.track);
  return { '--lg-record-template': tracks.join(' ') } as CSSProperties;
}

function cellPlacement(cell: DisplayCell): CSSProperties | undefined {
  if (cell.track === FULL_ROW) {
    return { gridColumn: '1 / -1' };
  }
  return cell.slot === undefined ? undefined : ({ '--lg-cell-slot': cell.slot } as CSSProperties);
}

function isEmptyText(value: unknown): boolean {
  return textValue(value).trim() === '';
}

function abilityAbbreviation(option: string): string {
  return option.slice(4, 7).toUpperCase();
}

function SaveValue({
  recordKey,
  group,
}: {
  readonly recordKey: string;
  readonly group: Extract<ListColumn, { kind: 'exclusive' }> | undefined;
}) {
  const options = group?.options ?? [];
  const values = usePresetValues(options.map((option) => `${recordKey}.${option.name}`));
  const dc = numberValue(usePresetValue(`${recordKey}.${SAVE_DC}`));
  const index = values.findIndex((value) => isSelected(value));
  const option = index === -1 ? undefined : options[index];
  const text =
    option === undefined || option.name === SAVE_NONE || dc === undefined || dc <= 0
      ? message('sheet.play.noValue')
      : `${abilityAbbreviation(option.name)} DC ${dc}`;

  return <span className="lg-compose-record__save">{text}</span>;
}

const LONG_TEXT_KEYS = new Set(['notes', 'text']);

function isLongTextColumn(path: string): boolean {
  const key = path.slice(path.lastIndexOf('.') + 1);
  return LONG_TEXT_KEYS.has(key);
}

function FieldCell({
  path,
  schema,
  live,
}: {
  readonly path: string;
  readonly schema: FieldSchema;
  readonly live: boolean;
}) {
  const { store } = usePresetContext();
  const stored = usePresetValue(path);
  const seeded = schema.type === 'number' && (stored === undefined || stored === null);
  const value = seeded ? schema.defaultValue : stored;

  return (
    <SheetFieldControl
      path={path}
      schema={schema}
      value={value}
      multiline={isLongTextColumn(path)}
      onChanged={live ? (next) => store.setPath(path, next) : undefined}
    />
  );
}

function isFlagSchema(schema: FieldSchema): boolean {
  return schema.isEditable && (schema.type === 'bool' || schema.flag === true);
}

function FlagMark({ path, label }: { readonly path: string; readonly label: string }) {
  const on = isSelected(usePresetValue(path));
  return (
    <span
      className="lg-compose-record__mark"
      role="img"
      aria-label={`${label}: ${message(on ? 'record.on' : 'record.off')}`}
      data-on={on ? 'true' : 'false'}
    >
      {on ? <CheckIcon /> : null}
    </span>
  );
}

function ExclusiveCell({
  recordKey,
  column,
}: {
  readonly recordKey: string;
  readonly column: Extract<ListColumn, { kind: 'exclusive' }>;
}) {
  const { store, editing } = usePresetContext();
  const shown = column.options.filter(
    (option) => column.id !== SAVE_GROUP || option.name !== SAVE_NONE,
  );
  const options = shown.map((option) => ({
    path: `${recordKey}.${option.name}`,
    schema: option.schema,
  }));
  const paths = column.options.map((option) => `${recordKey}.${option.name}`);
  const values = usePresetValues(paths);
  const selected = shown
    .map((option) => `${recordKey}.${option.name}`)
    .find((path) => isSelected(values[paths.indexOf(path)]));

  return (
    <SheetExclusiveControl
      group={{ id: column.id, options }}
      selectedPath={selected}
      controlId={`compose-${recordKey.replace(/[^a-zA-Z0-9_-]/g, '-')}-${column.id}`}
      onSelect={
        editing
          ? (next) => store.setExclusive(next === EXCLUSIVE_NONE_VALUE ? null : next, paths)
          : undefined
      }
    />
  );
}

interface AttackColumns {
  readonly name: string;
  readonly roll: string;
  readonly damage: string;
}

function AttackRollValue({
  recordKey,
  rowKey,
  sectionKey,
  attack,
  fallbackName,
  label,
}: {
  readonly recordKey: string;
  readonly rowKey: string;
  readonly sectionKey: string;
  readonly attack: AttackColumns;
  readonly fallbackName: string;
  readonly label: string;
}) {
  const storedName = textValue(usePresetValue(`${recordKey}.${attack.name}`)).trim();
  const modifier = numberValue(usePresetValue(`${recordKey}.${attack.roll}`));
  const name = storedName === '' ? fallbackName : storedName;
  const value =
    modifier === undefined ? message('sheet.play.noValue') : formatAttackModifier(modifier);
  const accessibleName = messageWith('sheet.play.attackRoll', { name, value });

  return (
    <RollableValue
      rowKey={rowKey}
      sectionKey={sectionKey}
      label={label}
      text={value}
      accessibleName={accessibleName}
      icon={<DieIcon shape="d20" />}
      className="lg-compose-record__roll"
    />
  );
}

function DamageValue({
  recordKey,
  rowKey,
  attack,
  fallbackName,
  label,
}: {
  readonly recordKey: string;
  readonly rowKey: string;
  readonly attack: AttackColumns;
  readonly fallbackName: string;
  readonly label: string;
}) {
  const text = textValue(usePresetValue(`${recordKey}.${attack.damage}`));
  const storedName = textValue(usePresetValue(`${recordKey}.${attack.name}`)).trim();
  const attackName = storedName === '' ? fallbackName : storedName;
  const roll = useExpressionRoll(rowKey, label);
  const expression = useMemo(() => parseDamageExpression(text), [text]);
  const damageRollName = messageWith('sheet.play.damageRoll', { name: attackName, value: text });

  if (expression === undefined) {
    return (
      <span className="lg-rollable lg-rollable--still" data-rollable="false">
        {text.trim() === '' ? message('sheet.play.noValue') : text}
      </span>
    );
  }

  return (
    <button
      type="button"
      className="lg-rollable lg-rollable--button lg-compose-record__roll"
      aria-label={damageRollName}
      title={damageRollName}
      onClick={() => roll(expression)}
    >
      <DieIcon shape={dieShapeFor(expression)} />
      {text}
    </button>
  );
}

function RecordCell({
  column,
  recordKey,
  playColumns,
  attack,
  rowKey,
  sectionKey,
  fallbackName,
}: {
  readonly column: ListColumn;
  readonly recordKey: string;
  readonly playColumns: readonly string[];
  readonly attack?: AttackColumns;
  readonly rowKey: string;
  readonly sectionKey: string;
  readonly fallbackName: string;
}) {
  const { editing, readOnly } = usePresetContext();

  if (column.kind === 'field') {
    const live = !readOnly && (editing || playColumns.includes(column.name));
    const isRoll = attack?.roll === column.name;
    const isDamage = attack?.damage === column.name;
    return (
      <>
        <span className="lg-compose-record__label">{columnLabel(column)}</span>
        <span className="lg-compose-record__control">
          {isRoll && attack !== undefined && readOnly ? (
            <PlainModifier path={`${recordKey}.${column.name}`} />
          ) : isRoll && attack !== undefined ? (
            <AttackRollValue
              recordKey={recordKey}
              rowKey={rowKey}
              sectionKey={sectionKey}
              attack={attack}
              fallbackName={fallbackName}
              label={columnLabel(column)}
            />
          ) : isDamage && !editing && !readOnly && attack !== undefined ? (
            <DamageValue
              recordKey={recordKey}
              rowKey={rowKey}
              attack={attack}
              fallbackName={fallbackName}
              label={columnLabel(column)}
            />
          ) : live || !isFlagSchema(column.schema) ? (
            <FieldCell path={`${recordKey}.${column.name}`} schema={column.schema} live={live} />
          ) : (
            <FlagMark path={`${recordKey}.${column.name}`} label={columnLabel(column)} />
          )}
        </span>
      </>
    );
  }

  return (
    <>
      <span className="lg-compose-record__label">{columnLabel(column)}</span>
      <ExclusiveCell recordKey={recordKey} column={column} />
    </>
  );
}

interface RecordRowProps {
  readonly list: SheetList;
  readonly recordID: string;
  readonly position: number;
  readonly columns: readonly DisplayCell[];
  readonly sectionKey: string;
  readonly rowDefault: boolean;
  readonly stacked: boolean;
  readonly compact: boolean;
  readonly count: number;
  readonly playColumns: readonly string[];
  readonly attack?: AttackColumns;
  readonly onMove?: (recordID: string, direction: -1 | 1) => void;
  readonly formRows?: readonly (readonly string[])[];
}

function PlainText({ path, className }: { readonly path: string; readonly className: string }) {
  return <span className={className}>{textValue(usePresetValue(path))}</span>;
}

function PlainModifier({ path }: { readonly path: string }) {
  const modifier = numberValue(usePresetValue(path));
  const text =
    modifier === undefined ? message('sheet.play.noValue') : formatAttackModifier(modifier);
  return <span className="lg-compose-record__roll">{text}</span>;
}

function CellSlot({
  cell,
  recordKey,
  playColumns,
  attack,
  rowKey,
  sectionKey,
  fallbackName,
  saveGroup,
  compact,
}: {
  readonly cell: DisplayCell;
  readonly recordKey: string;
  readonly playColumns: readonly string[];
  readonly attack?: AttackColumns;
  readonly rowKey: string;
  readonly sectionKey: string;
  readonly fallbackName: string;
  readonly saveGroup: Extract<ListColumn, { kind: 'exclusive' }> | undefined;
  readonly compact: boolean;
}) {
  const { editing, readOnly } = usePresetContext();
  const hidesEmpty = cell.track === FULL_ROW && !editing && cell.column?.kind === 'field';
  const empty = isEmptyText(usePresetValue(`${recordKey}.${cell.name}`));
  if (hidesEmpty && empty) {
    return null;
  }
  const wraps =
    compact &&
    !editing &&
    cell.column?.kind === 'field' &&
    cell.column.schema.type === 'text' &&
    (cell.name !== attack?.damage || readOnly);
  return (
    <span className={cellClassName(cell)} style={cellPlacement(cell)}>
      {cell.name === SAVE_CELL ? (
        <>
          <span className="lg-compose-record__label">{message('sheet.save')}</span>
          <SaveValue recordKey={recordKey} group={saveGroup} />
        </>
      ) : cell.column === undefined ? null : wraps ? (
        <PlainText
          path={`${recordKey}.${cell.name}`}
          className={`lg-compose-record__text${cell.name === 'name' ? ' lg-compose-record__text--name' : ''}`}
        />
      ) : (
        <RecordCell
          column={cell.column}
          recordKey={recordKey}
          playColumns={playColumns}
          attack={attack}
          rowKey={rowKey}
          sectionKey={sectionKey}
          fallbackName={fallbackName}
        />
      )}
    </span>
  );
}

function RecordRowView({
  list,
  recordID,
  position,
  columns,
  sectionKey,
  rowDefault,
  stacked,
  compact,
  count,
  playColumns,
  attack,
  onMove,
  formRows,
}: RecordRowProps) {
  const { store, editing, readOnly } = usePresetContext();
  const label = messageWith('record.rowLabel', { list: list.label, position });
  const key = recordRowKey(list.path, recordID);
  const attackColumns = rowDefault ? attack : undefined;
  const saveGroup = list.columns.find(
    (column): column is Extract<ListColumn, { kind: 'exclusive' }> =>
      column.kind === 'exclusive' && column.id === SAVE_GROUP,
  );
  const moveAndRemove = (
    <span className="lg-compose-record__actions">
      {onMove === undefined || count < 2 ? null : (
        <>
          <Button
            variant="ghost"
            size="sm"
            className="lg-compose-record__move lg-compose-record__move--up"
            icon={<ChevronDownIcon />}
            disabled={!editing || position === 1}
            name={messageWith('record.moveUp', { label })}
            onClick={() => onMove(recordID, -1)}
          >
            <span aria-hidden="true" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className="lg-compose-record__move lg-compose-record__move--down"
            icon={<ChevronDownIcon />}
            disabled={!editing || position === count}
            name={messageWith('record.moveDown', { label })}
            onClick={() => onMove(recordID, 1)}
          >
            <span aria-hidden="true" />
          </Button>
        </>
      )}
      {readOnly || store.removeRecord === undefined ? null : (
        <Button
          variant="ghost"
          size="sm"
          className="lg-compose-record__remove"
          disabled={!editing}
          icon={<CloseIcon />}
          name={messageWith('record.remove', { label })}
          onClick={() => store.removeRecord?.(list.path, recordID)}
        >
          <span aria-hidden="true" />
        </Button>
      )}
    </span>
  );
  const cellSlot = (cell: DisplayCell, index: number) => (
    <CellSlot
      key={`${cell.name}-${index}`}
      cell={cell}
      recordKey={key}
      playColumns={playColumns}
      attack={attackColumns}
      rowKey={key}
      sectionKey={sectionKey}
      fallbackName={label}
      saveGroup={saveGroup}
      compact={compact}
    />
  );

  if (formRows !== undefined) {
    return (
      <div
        className="lg-compose-record__row lg-compose-record__row--form"
        data-testid="compose-record-row"
        data-record-key={key}
      >
        <div className="lg-compose-record__form">
          <span className="lg-compose-record__form-lead">
            <span className="lg-compose-record__name">{label}</span>
          </span>
          {formRows.map((names, line) => (
            <div className="lg-compose-record__form-line" key={`line-${line}`}>
              {names.flatMap((name) => {
                const cell = columns.find((entry) => entry.name === name);
                return cell === undefined ? [] : [cellSlot(cell, line)];
              })}
            </div>
          ))}
        </div>
        {moveAndRemove}
      </div>
    );
  }

  return (
    <div className="lg-compose-record__row" data-testid="compose-record-row" data-record-key={key}>
      {stacked ? null : (
        <span className="lg-compose-record__lead">
          <span className="lg-compose-record__name">
            {rowDefault && attackColumns === undefined ? (
              <RollableValue rowKey={key} sectionKey={sectionKey} label={label} text={label} />
            ) : (
              label
            )}
          </span>
          {moveAndRemove}
        </span>
      )}
      <span className="lg-compose-record__cells">
        {columns.map((cell, index) => (
          <CellSlot
            key={`${cell.name}-${index}`}
            cell={cell}
            recordKey={key}
            playColumns={playColumns}
            attack={attackColumns}
            rowKey={key}
            sectionKey={sectionKey}
            fallbackName={label}
            saveGroup={saveGroup}
            compact={compact}
          />
        ))}
      </span>
    </div>
  );
}

function cellClassName(cell: DisplayCell): string {
  const base = cell.column === undefined ? 'lg-compose-record__cell' : cellClass(cell.column);
  return cell.track === FULL_ROW ? `${base} lg-compose-record__cell--full` : base;
}

function headerLabel(cell: DisplayCell): string {
  if (cell.name === SAVE_CELL) {
    return message('sheet.save');
  }
  return cell.column === undefined || cell.track === FULL_ROW ? '' : columnLabel(cell.column);
}

function RecordHeader({ cells }: { readonly cells: readonly DisplayCell[] }) {
  return (
    <div className="lg-compose-record__header" aria-hidden="true">
      <span className="lg-compose-record__lead" />
      <span className="lg-compose-record__cells">
        {cells.map((cell, index) => (
          <span
            className={cellClassName(cell)}
            style={cellPlacement(cell)}
            key={`${cell.name}-${index}`}
          >
            <span className="lg-compose-record__label">{headerLabel(cell)}</span>
          </span>
        ))}
      </span>
    </div>
  );
}

export function RecordTable({ piece }: { readonly piece: PresetRecordTablePiece }) {
  const { template, store, editing, readOnly } = usePresetContext();
  const list = useMemo(() => sheetList(template.fields, piece.list), [template, piece.list]);
  const info = useMemo(
    () => listInfos(template.fields).find((entry) => entry.path === piece.list),
    [template, piece.list],
  );
  const recordIDs = useRecordIDs(piece.list);
  const root = useRef<HTMLDivElement>(null);
  const pendingFocus = useRef<{ readonly key: string; readonly direction: -1 | 1 } | null>(null);
  const [notice, setNotice] = useState('');
  const move = useCallback(
    (recordID: string, direction: -1 | 1) => {
      const position = store.moveRecord?.(piece.list, recordID, direction);
      if (position !== undefined) {
        pendingFocus.current = { key: recordRowKey(piece.list, recordID), direction };
        setNotice(messageWith('record.moved', { position }));
      }
    },
    [store, piece.list],
  );

  useEffect(() => {
    const target = pendingFocus.current;
    if (target === null) {
      return;
    }
    pendingFocus.current = null;
    const row = root.current?.querySelector(`[data-record-key="${target.key}"]`);
    const [preferred, other] = target.direction === -1 ? ['up', 'down'] : ['down', 'up'];
    const button = (name: string) =>
      row?.querySelector<HTMLButtonElement>(`.lg-compose-record__move--${name}:not(:disabled)`);
    (button(preferred) ?? button(other))?.focus();
  });

  if (list === undefined || (!editing && piece.hideWhenEmpty === true && recordIDs.length === 0)) {
    return null;
  }

  const columns = displayCells(list, piece, editing);
  const tuned = columns.some((cell) => cell.track !== undefined);
  const stacked = piece.stacked === true && !editing;
  const formRows = editing ? piece.editRows : undefined;
  const compact = piece.compact === true && !editing;
  const spanned = columns.some((cell) => cell.track === FULL_ROW);
  const sectionKey = info?.section ?? sectionKeyOfRow(list.path);
  const rowDefault = info?.dice !== undefined;
  const attack =
    piece.nameColumn === undefined ||
    piece.rollColumn === undefined ||
    piece.damageColumn === undefined
      ? undefined
      : {
          name: piece.nameColumn,
          roll: piece.rollColumn,
          damage: piece.damageColumn,
        };
  const addDisabledReason =
    recordIDs.length >= list.capacity
      ? messageWith('record.atCapacity', { count: recordIDs.length, capacity: list.capacity })
      : undefined;

  return (
    <div
      ref={root}
      className={`lg-compose-record${tuned ? ' lg-compose-record--tuned' : ''}${
        stacked ? ' lg-compose-record--stacked' : ''
      }${spanned ? ' lg-compose-record--spanned' : ''}${compact ? ' lg-compose-record--compact' : ''}`}
      role="group"
      aria-label={list.label}
      data-testid="compose-record-table"
      style={recordTemplate(columns)}
    >
      <GroupTitle>{list.label}</GroupTitle>
      {recordIDs.length === 0 ? (
        <p className="lg-compose-record__empty">{message('record.empty')}</p>
      ) : (
        <>
          {stacked || formRows !== undefined ? null : <RecordHeader cells={columns} />}
          {recordIDs.map((recordID, index) => (
            <RecordRowView
              key={recordID}
              list={list}
              recordID={recordID}
              position={index + 1}
              columns={columns}
              sectionKey={sectionKey}
              rowDefault={rowDefault}
              stacked={stacked}
              compact={compact}
              count={recordIDs.length}
              playColumns={piece.playColumns ?? []}
              attack={attack}
              onMove={readOnly || store.moveRecord === undefined ? undefined : move}
              formRows={formRows}
            />
          ))}
        </>
      )}
      <p className="lg-visually-hidden" role="status" aria-live="polite">
        {notice}
      </p>
      {readOnly || compact || store.addRecord === undefined ? null : (
        <div className="lg-compose-record__add">
          <Button
            variant="ghost"
            size="sm"
            disabled={!editing}
            icon={<PlusIcon />}
            label={messageWith('record.add', { list: list.label })}
            disabledReason={addDisabledReason}
            onClick={() => store.addRecord?.(list.path)}
          />
        </div>
      )}
    </div>
  );
}
