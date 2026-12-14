import { useEffect, useLayoutEffect, useRef } from 'react';
import type { RollPart, RollResult } from '../dice/roll';
import { message, messageWith } from '../l10n/strings';
import { CloseIcon } from '../ui/icons';
import type { RollEntry } from './dice_history';
import { resolveRollPartLabel, type FieldLabelLookup } from './dice_label';
import { diceErrorMessageKey } from './dice_view';
import './dice.css';

export interface DicePanelProps {
  readonly results: readonly RollEntry[];
  readonly onDismiss: () => void;
  readonly labelForPath?: FieldLabelLookup;
}

function Rolls({ part }: { readonly part: RollPart }) {
  if (part.rolls === undefined) {
    return null;
  }
  if (part.discarded === undefined) {
    return (
      <span className="lg-dice-panel__rolls">
        {messageWith('dice.rolls', { rolls: part.rolls.join(', ') })}
      </span>
    );
  }
  const kept = part.rolls.filter((_, index) => !part.discarded?.includes(index));
  return (
    <span className="lg-dice-panel__rolls">
      <span aria-hidden="true">
        {part.rolls.map((roll, index) => (
          <span key={`${index}-${roll}`}>
            {index === 0 ? null : ', '}
            <span
              className={
                part.discarded?.includes(index)
                  ? 'lg-dice-panel__die lg-dice-panel__die--dropped'
                  : 'lg-dice-panel__die lg-dice-panel__die--kept'
              }
            >
              {roll}
            </span>
          </span>
        ))}
      </span>
      <span className="lg-dice-panel__sr">
        {messageWith('dice.keptRolls', {
          rolls: part.rolls.join(', '),
          kept: kept.join(', '),
        })}
      </span>
    </span>
  );
}

function Breakdown({
  result,
  labelForPath,
}: {
  readonly result: RollResult;
  readonly labelForPath?: FieldLabelLookup;
}) {
  const visible = result.parts.filter((part) => part.path === undefined || part.value !== 0);
  return (
    <ul className="lg-dice-panel__parts">
      {visible.map((part, index) => (
        <li className="lg-dice-panel__part" key={`${index}-${part.path ?? part.label}`}>
          <span className="lg-dice-panel__sign">{part.sign === 1 ? '+' : '-'}</span>
          <span className="lg-dice-panel__label">
            {part.path === undefined ? part.label : resolveRollPartLabel(part.path, labelForPath)}
          </span>
          <Rolls part={part} />
          <span className="lg-dice-panel__value">{part.value}</span>
        </li>
      ))}
    </ul>
  );
}

const MODE_KEYS = {
  advantage: 'dice.mode.advantage',
  disadvantage: 'dice.mode.disadvantage',
} as const;

function modeKey(mode: RollEntry['mode']) {
  return mode === 'advantage' || mode === 'disadvantage' ? MODE_KEYS[mode] : undefined;
}

function Result({
  entry,
  labelForPath,
}: {
  readonly entry: RollEntry;
  readonly labelForPath?: FieldLabelLookup;
}) {
  const key = modeKey(entry.mode);
  if (entry.outcome.ok) {
    return (
      <>
        <p className="lg-dice-panel__total">
          <span className="lg-dice-panel__total-label">
            {entry.label}
            {key !== undefined && <span className="lg-dice-panel__mode">{message(key)}</span>}
          </span>
          <span className="lg-dice-panel__total-value">{entry.outcome.value.total}</span>
        </p>
        {entry.verdict === undefined ? null : (
          <p className={`lg-dice-panel__verdict lg-dice-panel__verdict--${entry.verdict.tone}`}>
            {message(entry.verdict.label)}
          </p>
        )}
        {entry.outcome.value.minimum !== undefined && (
          <p className="lg-dice-panel__minimum">
            {messageWith('dice.minimum', { minimum: entry.outcome.value.minimum })}
          </p>
        )}
        <Breakdown result={entry.outcome.value} labelForPath={labelForPath} />
      </>
    );
  }

  return (
    <>
      <p className="lg-dice-panel__total">
        <span className="lg-dice-panel__total-label">
          {entry.label}
          {key !== undefined && <span className="lg-dice-panel__mode">{message(key)}</span>}
        </span>
      </p>
      <p className="lg-dice-panel__error">
        {message(diceErrorMessageKey(entry.outcome.error.class))}
      </p>
    </>
  );
}

export const FLOATING_FLOOR_ATTRIBUTE = 'data-floating-floor';

const FLOOR_SELECTOR = `[${FLOATING_FLOOR_ATTRIBUTE}]`;

export function floorOffset(viewportHeight: number, floorTop: number | undefined): number {
  if (floorTop === undefined || !Number.isFinite(floorTop)) return 0;
  return Math.max(0, Math.min(viewportHeight, viewportHeight - floorTop));
}

const PANEL_EDGE = 16;

export interface PanelPlacement {
  readonly side: 'above' | 'below';
  readonly room: number;
  readonly offset: number;
  readonly top: number;
}

export function placePanelBeside(
  viewportHeight: number,
  floor: { readonly top: number; readonly bottom: number } | undefined,
): PanelPlacement {
  if (floor === undefined || !Number.isFinite(floor.top) || !Number.isFinite(floor.bottom)) {
    return {
      side: 'above',
      room: Math.max(0, viewportHeight - 2 * PANEL_EDGE),
      offset: 0,
      top: PANEL_EDGE,
    };
  }
  const above = Math.max(0, floor.top - 2 * PANEL_EDGE);
  const below = Math.max(0, viewportHeight - floor.bottom - 2 * PANEL_EDGE);
  if (above >= below) {
    return {
      side: 'above',
      room: above,
      offset: floorOffset(viewportHeight, floor.top),
      top: PANEL_EDGE,
    };
  }
  return { side: 'below', room: below, offset: 0, top: floor.bottom + PANEL_EDGE };
}

function floorExtent(): { readonly top: number; readonly bottom: number } | undefined {
  let extent: { top: number; bottom: number } | undefined;
  for (const floor of document.querySelectorAll<HTMLElement>(FLOOR_SELECTOR)) {
    const rect = floor.getBoundingClientRect();
    const bottom = Number.isFinite(rect.bottom) ? rect.bottom : rect.top;
    extent =
      extent === undefined
        ? { top: rect.top, bottom }
        : { top: Math.min(extent.top, rect.top), bottom: Math.max(extent.bottom, bottom) };
  }
  return extent;
}

function placePanel(element: HTMLElement | null): void {
  if (element === null) return;
  const placement = placePanelBeside(window.innerHeight, floorExtent());
  element.dataset.placement = placement.side;
  const values: Array<[string, string]> = [
    ['--dice-floor', `${placement.offset}px`],
    ['--dice-top', `${placement.top}px`],
    ['--dice-room', `${placement.room}px`],
  ];
  for (const [name, value] of values) {
    if (element.style.getPropertyValue(name) !== value) {
      element.style.setProperty(name, value);
    }
  }
}

function isFloorNode(node: Node): boolean {
  if (node.nodeType !== Node.ELEMENT_NODE) {
    return false;
  }
  const element = node as Element;
  return element.matches(FLOOR_SELECTOR) || element.querySelector(FLOOR_SELECTOR) !== null;
}

function touchesFloor(records: readonly MutationRecord[]): boolean {
  return records.some(
    (record) =>
      record.type === 'attributes' ||
      [...record.addedNodes, ...record.removedNodes].some(isFloorNode),
  );
}

function useFloatAboveFloor(panel: React.RefObject<HTMLDivElement | null>) {
  useLayoutEffect(() => {
    const place = () => placePanel(panel.current);
    const resizer = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(place);
    let observed: readonly HTMLElement[] = [];
    const track = () => {
      const floors = [...document.querySelectorAll<HTMLElement>(FLOOR_SELECTOR)];
      if (
        floors.length === observed.length &&
        floors.every((floor, index) => floor === observed[index])
      ) {
        return;
      }
      resizer?.disconnect();
      observed = floors;
      for (const floor of floors) {
        resizer?.observe(floor);
      }
    };
    const refresh = () => {
      track();
      place();
    };
    refresh();
    window.addEventListener('scroll', place, { passive: true });
    window.addEventListener('resize', refresh);
    document.addEventListener('transitionend', place);
    const mutations =
      typeof MutationObserver === 'undefined'
        ? undefined
        : new MutationObserver((records) => {
            if (touchesFloor(records)) {
              refresh();
            }
          });
    mutations?.observe(document.body, {
      childList: true,
      subtree: true,
      attributes: true,
      attributeFilter: [FLOATING_FLOOR_ATTRIBUTE],
    });
    return () => {
      window.removeEventListener('scroll', place);
      window.removeEventListener('resize', refresh);
      document.removeEventListener('transitionend', place);
      mutations?.disconnect();
      resizer?.disconnect();
    };
  }, [panel]);
}

export function DicePanel({ results, onDismiss, labelForPath }: DicePanelProps) {
  const panel = useRef<HTMLDivElement>(null);
  useFloatAboveFloor(panel);
  useLayoutEffect(() => {
    placePanel(panel.current);
  });
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        onDismiss();
      }
    };
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [onDismiss]);

  const newest = results[0];
  if (newest === undefined) {
    return null;
  }
  const announcement =
    newest.outcome.ok === false
      ? message(diceErrorMessageKey(newest.outcome.error.class))
      : newest.verdict !== undefined
        ? messageWith('dice.rolledVerdict', {
            label: newest.label,
            total: newest.outcome.value.total,
            verdict: message(newest.verdict.label),
          })
        : newest.mode === 'advantage'
          ? messageWith('dice.rolledAdvantage', {
              label: newest.label,
              total: newest.outcome.value.total,
            })
          : newest.mode === 'disadvantage'
            ? messageWith('dice.rolledDisadvantage', {
                label: newest.label,
                total: newest.outcome.value.total,
              })
            : messageWith('dice.rolled', {
                label: newest.label,
                total: newest.outcome.value.total,
              });

  return (
    <div ref={panel} className="lg-dice-panel">
      <p className="lg-dice-panel__sr" role="status" aria-live="polite" aria-atomic="true">
        {announcement}
      </p>
      <ol className="lg-dice-panel__history" aria-label={message('dice.history')}>
        {results.map((entry) => (
          <li className="lg-dice-panel__entry" key={entry.id}>
            <Result entry={entry} labelForPath={labelForPath} />
          </li>
        ))}
      </ol>
      <button
        type="button"
        className="lg-dice-panel__dismiss"
        aria-label={message('common.close')}
        title={message('common.close')}
        onClick={onDismiss}
      >
        <CloseIcon className="lg-dice-panel__close" />
      </button>
    </div>
  );
}
