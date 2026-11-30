import type { DiceResult } from '../dice/errors';
import type { RollMode, RollResult } from '../dice/roll';
import type { MessageKey } from '../l10n/strings';

export const ROLL_HISTORY_LIMIT = 3;

export type RollVerdictTone = 'critical' | 'special' | 'success' | 'failure' | 'fumble';

export interface RollVerdict {
  readonly label: MessageKey;
  readonly tone: RollVerdictTone;
}

export interface RollEntry {
  readonly id: number;
  readonly label: string;
  readonly outcome: DiceResult<RollResult>;
  readonly mode?: RollMode;
  readonly verdict?: RollVerdict;
}

export function rememberRoll(
  history: readonly RollEntry[],
  entry: RollEntry,
): readonly RollEntry[] {
  return [entry, ...history].slice(0, ROLL_HISTORY_LIMIT);
}
