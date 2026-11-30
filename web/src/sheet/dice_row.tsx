import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
  type ReactNode,
} from 'react';
import { createPortal } from 'react-dom';
import type { DiceBlock } from '../api/models/dice';
import {
  performRoll,
  keepForMode,
  rollExpression,
  rollsD20,
  type RollMode,
  type RollResult,
} from '../dice/roll';
import type { DiceResult } from '../dice/errors';
import type { Expression } from '../dice/parse';
import type { DiceSchema } from '../dice/fit';
import type { DiceDefaults, Resolution } from '../dice/resolve';
import { message, messageWith } from '../l10n/strings';
import type { RowActionsInfo, SectionFrameProps, SheetFormFrames } from '../engine/sheet_form';
import { markLabel } from '../engine/sheet_form';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { DiceIcon, PencilIcon } from '../ui/icons';
import type { DiceCheck, DiceStore, DiceTarget } from './dice_store';
import type { PendingDiceKeys } from './sheet_edit';
import {
  diceErrorMessageKey,
  diceSummary,
  isNotD20Test,
  resolveRowForSheet,
  type DiceMarking,
} from './dice_view';
import { DicePanel } from './dice_panel';
import type { FieldLabelLookup } from './dice_label';
import { rememberRoll, type RollEntry, type RollVerdict } from './dice_history';
import { opensRollModeMenu, RollModeDialog, rollModeFromClick } from './roll_mode';
import { DieIcon, dieShapeFor } from './die_icon';
import './dice.css';

export const LONG_PRESS_MS = 500;

export const DiceEditLockContext = createContext(false);

export interface DiceContextValue {
  readonly store: DiceStore;
  readonly schema: DiceSchema;
  readonly defaults: DiceDefaults;
  readonly check: DiceCheck;
  readonly rowKeys: ReadonlySet<string>;
  readonly sectionRows: ReadonlyMap<string, readonly string[]>;
  readonly isRowKey?: (key: string) => boolean;
  readonly notD20: DiceMarking;
  readonly labelForPath?: FieldLabelLookup;
  readonly savedValues: () => Record<string, unknown>;
  readonly draftValues: () => Record<string, unknown>;
}

const DiceContext = createContext<DiceContextValue | null>(null);

function useDiceContext(): DiceContextValue {
  const value = useContext(DiceContext);
  if (value === null) {
    throw new Error('the Dice controls need a DiceProvider above them');
  }
  return value;
}

export function useDiceBlock(store: DiceStore): DiceBlock {
  return useSyncExternalStore(store.subscribe, store.getBlock);
}

export function usePendingDiceKeys(store: DiceStore): PendingDiceKeys {
  return useSyncExternalStore(store.subscribe, store.getPendingKeys);
}

interface RollSession {
  readonly rowKey: string;
  readonly label: string;
  readonly outcome: DiceResult<RollResult>;
  readonly mode?: RollMode;
  readonly verdict?: RollVerdict;
}

interface EditRequest {
  readonly target: DiceTarget;
  readonly keyName: string;
  readonly label: string;
  readonly current: string;
}

interface DiceSession {
  readonly editing: string | null;
  readonly openEditor: (request: EditRequest) => void;
  readonly sendRoll: (session: RollSession) => void;
}

const DiceSessionContext = createContext<DiceSession>({
  editing: null,
  openEditor: () => undefined,
  sendRoll: () => undefined,
});

function editKeyOf(target: DiceTarget, keyName: string): string {
  return `${target}:${keyName}`;
}

export function DiceProvider({
  value,
  children,
  onRoll,
}: {
  readonly value: DiceContextValue;
  readonly children: ReactNode;
  readonly onRoll?: () => void;
}) {
  const [rolls, setRolls] = useState<readonly RollEntry[]>([]);
  const [request, setRequest] = useState<EditRequest | null>(null);
  const returnFocus = useRef<HTMLElement | null>(null);
  const rollCount = useRef(0);
  const dismiss = useCallback(() => setRolls([]), []);
  const sendRoll = useCallback(
    (next: RollSession) => {
      rollCount.current += 1;
      setRolls((history) =>
        rememberRoll(history, {
          id: rollCount.current,
          label: next.label,
          outcome: next.outcome,
          mode: next.mode,
          verdict: next.verdict,
        }),
      );
      onRoll?.();
    },
    [onRoll],
  );
  const openEditor = useCallback((next: EditRequest) => {
    returnFocus.current =
      document.activeElement instanceof HTMLElement ? document.activeElement : null;
    setRolls([]);
    setRequest(next);
  }, []);
  const closeEditor = useCallback(() => {
    setRequest(null);
    returnFocus.current?.focus();
    returnFocus.current = null;
  }, []);
  const editing = request === null ? null : editKeyOf(request.target, request.keyName);
  const session = useMemo<DiceSession>(
    () => ({ editing, openEditor, sendRoll }),
    [editing, openEditor, sendRoll],
  );

  return (
    <DiceContext.Provider value={value}>
      <DiceSessionContext.Provider value={session}>
        {children}
        {request !== null &&
          createPortal(
            <DiceEditor
              key={editing}
              target={request.target}
              keyName={request.keyName}
              label={request.label}
              current={request.current}
              onClose={closeEditor}
            />,
            document.body,
          )}
        {rolls.length > 0 &&
          createPortal(
            <DicePanel
              key={rolls[0].id}
              results={rolls}
              onDismiss={dismiss}
              labelForPath={value.labelForPath}
            />,
            document.body,
          )}
      </DiceSessionContext.Provider>
    </DiceContext.Provider>
  );
}

interface DiceEditorProps {
  readonly target: DiceTarget;
  readonly keyName: string;
  readonly label: string;
  readonly current: string;
  readonly onClose: () => void;
}

function DiceEditor({ target, keyName, label, current, onClose }: DiceEditorProps) {
  const dice = useDiceContext();
  const [text, setText] = useState(current);
  const [errorText, setErrorText] = useState<string | undefined>(undefined);
  const input = useRef<HTMLInputElement>(null);
  const inputId = `dice-expression-${target}-${keyName.replace(/[^a-zA-Z0-9_-]/g, '-')}`;
  const errorId = `${inputId}-error`;

  const save = (expression: string | null | undefined) => {
    const change =
      target === 'row'
        ? dice.store.setRow(keyName, expression)
        : dice.store.setSection(keyName, expression);
    if (!change.ok) {
      setErrorText(message(diceErrorMessageKey(change.error.class)));
      return;
    }
    onClose();
  };

  const submit = () => {
    const expression = text.trim();
    const error = dice.check(target, keyName, expression);
    if (error !== undefined) {
      setErrorText(message(diceErrorMessageKey(error.class)));
      return;
    }
    setErrorText(undefined);
    save(expression);
  };

  const title =
    target === 'section'
      ? messageWith('dice.editSection', { label })
      : messageWith('dice.edit', { label });

  return (
    <Dialog open title={title} onClose={onClose} initialFocusRef={input}>
      <form
        className="lg-dice-editor"
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        {target === 'section' && (
          <p className="lg-dice-editor__note">{message('dice.sectionNote')}</p>
        )}
        <label className="lg-dice-editor__label" htmlFor={inputId}>
          {message('dice.expressionLabel')}
        </label>
        <input
          ref={input}
          id={inputId}
          className="lg-dice-editor__input"
          type="text"
          value={text}
          placeholder={message('dice.expressionHint')}
          autoComplete="off"
          autoCapitalize="off"
          spellCheck={false}
          aria-invalid={errorText !== undefined}
          aria-describedby={errorText !== undefined ? errorId : undefined}
          onChange={(event) => {
            setText(event.target.value);
            setErrorText(undefined);
          }}
        />
        {errorText !== undefined && (
          <p id={errorId} className="lg-dice-editor__error" role="alert">
            {errorText}
          </p>
        )}
        <div className="lg-dice-editor__alternatives">
          <Button
            variant="ghost"
            size="sm"
            label={message('dice.useTemplate')}
            onClick={() => save(undefined)}
          />
          <Button
            variant="ghost"
            size="sm"
            label={message('dice.noDice')}
            onClick={() => save(null)}
          />
        </div>
        <div className="lg-dice-editor__actions">
          <Button variant="secondary" size="md" label={message('dice.cancel')} onClick={onClose} />
          <Button variant="primary" size="md" type="submit" label={message('dice.save')} />
        </div>
      </form>
    </Dialog>
  );
}

function rowOffersEdit(resolution: Resolution): boolean {
  return (
    resolution.rollable ||
    resolution.source === 'sheet-row-off' ||
    resolution.source === 'sheet-section-off'
  );
}

function useRowResolution(rowKey: string, sectionKey: string): Resolution {
  const dice = useDiceContext();
  const block = useDiceBlock(dice.store);
  return resolveRowForSheet({
    rowKey,
    sectionKey,
    schema: dice.schema,
    defaults: dice.defaults,
    rowKeys: dice.rowKeys,
    sectionRows: dice.sectionRows,
    isRowKey: dice.isRowKey,
    block,
  });
}

export interface RowRoll {
  readonly resolution: Resolution;
  readonly offersMode: boolean;
  readonly hasD20Term: boolean;
  readonly roll: (mode?: RollMode) => void;
}

export function useRowRoll(rowKey: string, sectionKey: string, label: string): RowRoll {
  const dice = useDiceContext();
  const { sendRoll } = useContext(DiceSessionContext);
  const resolution = useRowResolution(rowKey, sectionKey);
  const roll = useCallback(
    (mode: RollMode = 'normal') => {
      sendRoll({
        rowKey,
        label,
        mode,
        outcome: performRoll(resolution, {
          rowKey,
          values: dice.savedValues(),
          draft: dice.draftValues(),
          keep: keepForMode(mode),
        }),
      });
    },
    [dice, resolution, rowKey, label, sendRoll],
  );
  const hasD20Term = resolution.rollable && rollsD20(resolution.parsed);
  const offersMode = hasD20Term && !isNotD20Test(dice.notD20, rowKey, sectionKey);
  return { resolution, offersMode, hasD20Term, roll };
}

export function useExpressionRoll(
  rowKey: string,
  label: string,
  verdictFor?: (total: number) => RollVerdict | undefined,
): (expression: Expression) => void {
  const dice = useDiceContext();
  const { sendRoll } = useContext(DiceSessionContext);
  return useCallback(
    (expression: Expression) => {
      const outcome = rollExpression(expression, {
        rowKey,
        values: dice.savedValues(),
        draft: dice.draftValues(),
      });
      const verdict = outcome.ok ? verdictFor?.(outcome.value.total) : undefined;
      sendRoll({
        rowKey,
        label,
        outcome,
        ...(verdict === undefined ? {} : { verdict }),
      });
    },
    [dice, rowKey, label, verdictFor, sendRoll],
  );
}

export function DiceRowActions({ rowKey, sectionKey, label }: RowActionsInfo) {
  const { editing, openEditor } = useContext(DiceSessionContext);
  const pressTimer = useRef<number | undefined>(undefined);
  const longPressed = useRef(false);
  const [choosing, setChoosing] = useState(false);
  const { resolution, offersMode, hasD20Term, roll } = useRowRoll(rowKey, sectionKey, label);
  const isEditing = editing === editKeyOf('row', rowKey);
  const locked = useContext(DiceEditLockContext);
  const showEdit = !locked && rowOffersEdit(resolution);
  const edit = () => {
    if (!locked) {
      openEditor({ target: 'row', keyName: rowKey, label, current: resolution.expression ?? '' });
    }
  };
  const rollWith = (mode: RollMode) => {
    setChoosing(false);
    roll(mode);
  };

  const cancelPress = () => {
    if (pressTimer.current !== undefined) {
      window.clearTimeout(pressTimer.current);
      pressTimer.current = undefined;
    }
  };

  const startPress = () => {
    longPressed.current = false;
    cancelPress();
    pressTimer.current = window.setTimeout(() => {
      pressTimer.current = undefined;
      longPressed.current = true;
      if (!offersMode && hasD20Term) {
        roll('normal');
        return;
      }
      edit();
    }, LONG_PRESS_MS);
  };

  useEffect(() => cancelPress, []);

  if (!resolution.rollable && !showEdit) {
    return null;
  }

  const summary = resolution.rollable ? diceSummary(resolution.parsed) : undefined;
  const editName = messageWith('dice.edit', { label });

  return (
    <span className="lg-dice-actions">
      {resolution.rollable && (
        <button
          type="button"
          className="lg-dice-button lg-dice-button--roll"
          aria-label={
            summary === undefined
              ? messageWith('dice.roll', { label })
              : messageWith('dice.rollWith', { label, dice: summary })
          }
          aria-haspopup={offersMode ? 'dialog' : undefined}
          onPointerDown={startPress}
          onPointerUp={cancelPress}
          onPointerLeave={cancelPress}
          onPointerCancel={cancelPress}
          onContextMenu={
            hasD20Term
              ? (event) => {
                  event.preventDefault();
                  if (offersMode) {
                    setChoosing(true);
                  } else {
                    roll('normal');
                  }
                }
              : undefined
          }
          onKeyDown={
            hasD20Term
              ? (event) => {
                  if (opensRollModeMenu(event)) {
                    event.preventDefault();
                    if (offersMode) {
                      setChoosing(true);
                    } else {
                      roll('normal');
                    }
                  }
                }
              : undefined
          }
          onClick={(event) => {
            if (longPressed.current) {
              longPressed.current = false;
              return;
            }
            roll(offersMode ? rollModeFromClick(event) : 'normal');
          }}
        >
          <DieIcon shape={dieShapeFor(resolution.parsed)} />
          <span className="lg-dice-button__text">{summary ?? message('dice.rollShort')}</span>
        </button>
      )}
      {showEdit && (
        <button
          type="button"
          className="lg-dice-button lg-dice-button--icon"
          aria-label={editName}
          title={editName}
          aria-haspopup="dialog"
          aria-expanded={isEditing}
          data-dice-off={resolution.rollable ? undefined : ''}
          onClick={edit}
        >
          {resolution.rollable ? <PencilIcon className="lg-dice-icon" /> : <DieIcon off />}
        </button>
      )}
      {choosing && (
        <RollModeDialog label={label} onChoose={rollWith} onClose={() => setChoosing(false)} />
      )}
    </span>
  );
}

function sectionExpression(block: DiceBlock, defaults: DiceDefaults, sectionKey: string): string {
  if (Object.hasOwn(block.section, sectionKey)) {
    return block.section[sectionKey] ?? '';
  }
  return defaults.sectionDice?.[sectionKey] ?? '';
}

export function DiceSectionFrame({
  sectionKey,
  label,
  className,
  title,
  children,
}: SectionFrameProps) {
  const dice = useDiceContext();
  const block = useDiceBlock(dice.store);
  const pending = usePendingDiceKeys(dice.store).section.has(sectionKey);
  const { editing, openEditor } = useContext(DiceSessionContext);
  const isEditing = editing === editKeyOf('section', sectionKey);
  const locked = useContext(DiceEditLockContext);

  const expression = sectionExpression(block, dice.defaults, sectionKey);
  const name = messageWith('dice.editSection', { label });

  return (
    <section className={className} data-section-key={sectionKey}>
      <div className="lg-dice-section">
        {title}
        {pending && (
          <span className="lg-field-row__mark" data-mark="modified">
            {markLabel('modified')}
          </span>
        )}
        <button
          type="button"
          disabled={locked}
          className="lg-dice-button lg-dice-button--icon lg-dice-section__button"
          aria-label={name}
          title={name}
          aria-haspopup="dialog"
          aria-expanded={isEditing}
          data-dice-set={expression === '' ? undefined : ''}
          onClick={() =>
            openEditor({ target: 'section', keyName: sectionKey, label, current: expression })
          }
        >
          <DiceIcon className="lg-dice-icon" />
        </button>
      </div>
      {children}
    </section>
  );
}

export const DICE_FRAMES: SheetFormFrames = { Section: DiceSectionFrame };
