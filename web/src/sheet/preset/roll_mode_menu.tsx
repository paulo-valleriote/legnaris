import { useId, useSyncExternalStore } from 'react';
import { message } from '../../l10n/strings';
import { MODE_KEYS, MODE_ORDER } from '../roll_mode';
import { usePresetContext } from './preset_context';

export const COMPACT_ROLL_QUERY = '(max-width: 39.99rem)';

function subscribeCompact(onChange: () => void): () => void {
  if (typeof window.matchMedia !== 'function') {
    return () => undefined;
  }
  const query = window.matchMedia(COMPACT_ROLL_QUERY);
  query.addEventListener('change', onChange);
  return () => query.removeEventListener('change', onChange);
}

function readCompact(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia(COMPACT_ROLL_QUERY).matches;
}

export function useCompactRoll(): boolean {
  return useSyncExternalStore(subscribeCompact, readCompact, () => false);
}

export function RollModeMenuItems() {
  const { rollMode, setRollMode, readOnly, review } = usePresetContext();
  const compact = useCompactRoll();
  const labelId = useId();

  if (readOnly || review || !compact) {
    return null;
  }

  return (
    <div
      className="lg-sheet__more-roll"
      role="group"
      aria-labelledby={labelId}
      data-testid="sheet-more-roll"
    >
      <p id={labelId} className="lg-sheet__more-roll-label" aria-hidden="true">
        {message('preset.rollMode.label')}
      </p>
      {MODE_ORDER.map((mode) => (
        <button
          key={mode}
          className="lg-sheet__more-item"
          type="button"
          role="menuitemradio"
          aria-checked={rollMode === mode}
          onClick={() => setRollMode(mode)}
        >
          {message(MODE_KEYS[mode])}
        </button>
      ))}
    </div>
  );
}
