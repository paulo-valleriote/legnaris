import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { parseDice } from '../../dice/parse';
import type { Resolution } from '../../dice/resolve';
import type { RollMode } from '../../dice/roll';
import { messageWith } from '../../l10n/strings';
import { nameWithVisibleText } from '../inline_edit';
import { LONG_PRESS_MS, useExpressionRoll, useRowRoll } from '../dice_row';
import type { RollVerdict } from '../dice_history';
import { diceSummary } from '../dice_view';
import { opensRollModeMenu, RollModeDialog, rollModeFromClick } from '../roll_mode';
import { usePresetContext } from './preset_context';
import './rollable_value.css';

export function rollAccessibleName(label: string, resolution: Resolution): string {
  const summary = resolution.rollable ? diceSummary(resolution.parsed) : undefined;
  return summary === undefined
    ? messageWith('dice.roll', { label })
    : messageWith('dice.rollWith', { label, dice: summary });
}

export interface RollableValueProps {
  readonly rowKey: string;
  readonly sectionKey: string;
  readonly label: string;
  readonly text: string;
  readonly allowRoll?: boolean;
  readonly className?: string;
  readonly accessibleName?: string;
  readonly icon?: ReactNode;
  readonly expression?: string;
  readonly verdictFor?: (total: number) => RollVerdict | undefined;
}

export function RollableValue(props: RollableValueProps) {
  const { readOnly, review } = usePresetContext();
  return readOnly || review ? <StillValue {...props} /> : <InteractiveRollableValue {...props} />;
}

function StillValue({ text, className, accessibleName, icon }: RollableValueProps) {
  const classes = ['lg-rollable', className].filter((entry): entry is string => !!entry).join(' ');
  return (
    <span className={`${classes} lg-rollable--still`} data-rollable="false" title={accessibleName}>
      {icon}
      {text}
    </span>
  );
}

function InteractiveRollableValue({
  rowKey,
  sectionKey,
  label,
  text,
  allowRoll = true,
  className,
  accessibleName,
  icon,
  expression,
  verdictFor,
}: RollableValueProps) {
  const rowRoll = useRowRoll(rowKey, sectionKey, label);
  const sendExpression = useExpressionRoll(rowKey, label, verdictFor);
  const parsed = useMemo(
    () => (expression === undefined ? undefined : parseDice(expression)),
    [expression],
  );
  const explicit = parsed !== undefined && parsed.ok ? parsed : undefined;
  const resolution: Resolution =
    explicit === undefined
      ? rowRoll.resolution
      : {
          source: 'template-row',
          expression: expression ?? '',
          rollable: true,
          parsed: explicit.value,
        };
  const offersMode = explicit === undefined ? rowRoll.offersMode : false;
  const hasD20Term = explicit === undefined ? rowRoll.hasD20Term : false;
  const roll = (mode?: RollMode) => {
    if (explicit === undefined) {
      rowRoll.roll(mode);
      return;
    }
    sendExpression(explicit.value);
  };
  const { rollMode, consumeRollMode } = usePresetContext();
  const [choosing, setChoosing] = useState(false);
  const pressTimer = useRef<number | undefined>(undefined);
  const longPressed = useRef(false);
  const classes = ['lg-rollable', className].filter((entry): entry is string => !!entry).join(' ');
  const content = (
    <>
      {icon}
      {text}
    </>
  );

  const cancelPress = () => {
    if (pressTimer.current !== undefined) {
      window.clearTimeout(pressTimer.current);
      pressTimer.current = undefined;
    }
  };

  useEffect(() => cancelPress, []);

  if (!allowRoll || !resolution.rollable) {
    return (
      <span
        className={`${classes} lg-rollable--still`}
        data-rollable="false"
        title={accessibleName}
      >
        {content}
      </span>
    );
  }

  const rollOnce = (mode: RollMode, consume: boolean) => {
    roll(mode);
    if (consume) {
      consumeRollMode();
    }
  };

  const rollWith = (mode: RollMode) => {
    cancelPress();
    setChoosing(false);
    rollOnce(mode, false);
  };

  const startPress = () => {
    longPressed.current = false;
    cancelPress();
    pressTimer.current = window.setTimeout(() => {
      pressTimer.current = undefined;
      longPressed.current = true;
      setChoosing(true);
    }, LONG_PRESS_MS);
  };

  const openChoice = () => {
    cancelPress();
    setChoosing(true);
  };

  return (
    <>
      <button
        type="button"
        className={`${classes} lg-rollable--button`}
        data-rollable="true"
        aria-label={nameWithVisibleText(
          accessibleName ?? rollAccessibleName(label, resolution),
          text,
        )}
        aria-haspopup={offersMode ? 'dialog' : undefined}
        title={accessibleName}
        onPointerDown={offersMode ? startPress : undefined}
        onPointerUp={offersMode ? cancelPress : undefined}
        onPointerLeave={offersMode ? cancelPress : undefined}
        onPointerCancel={offersMode ? cancelPress : undefined}
        onContextMenu={
          hasD20Term
            ? (event) => {
                event.preventDefault();
                if (offersMode) {
                  openChoice();
                } else {
                  rollOnce('normal', false);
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
                    openChoice();
                  } else {
                    rollOnce('normal', false);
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
          if (!offersMode) {
            rollOnce('normal', false);
          } else if (event.shiftKey || event.altKey) {
            rollOnce(rollModeFromClick(event), false);
          } else {
            rollOnce(rollMode, true);
          }
        }}
      >
        {content}
      </button>
      {choosing && (
        <RollModeDialog label={label} onChoose={rollWith} onClose={() => setChoosing(false)} />
      )}
    </>
  );
}
