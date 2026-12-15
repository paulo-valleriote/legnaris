import { valueAtPath } from '../api/models/sheet';
import { setPathValue } from '../engine/sheet_defaults';
import { numberValue } from './preset/values';

export interface HitPointsPair {
  readonly current: string;
  readonly max: string;
}

export const HIT_POINTS_PAIRS: readonly HitPointsPair[] = [
  { current: 'combat.hp.current', max: 'combat.hp.max' },
  { current: 'hitPoints.current', max: 'hitPoints.maximum' },
];

export function hitPointsCeiling(
  data: Record<string, unknown>,
  pair: HitPointsPair,
): number | undefined {
  const max = numberValue(valueAtPath(data, pair.max));
  return max === undefined || max <= 0 ? undefined : Math.trunc(max);
}

export function capHitPoints(data: Record<string, unknown>): Map<string, number> {
  const capped = new Map<string, number>();
  for (const pair of HIT_POINTS_PAIRS) {
    const ceiling = hitPointsCeiling(data, pair);
    const current = numberValue(valueAtPath(data, pair.current));
    if (ceiling !== undefined && current !== undefined && current > ceiling) {
      setPathValue(data, pair.current, ceiling);
      capped.set(pair.current, ceiling);
    }
  }
  return capped;
}

export function capsFromResult(
  sent: (path: string) => unknown,
  saved: Record<string, unknown>,
): Map<string, number> {
  const capped = new Map<string, number>();
  for (const pair of HIT_POINTS_PAIRS) {
    const ceiling = hitPointsCeiling(saved, pair);
    const sentCurrent = numberValue(sent(pair.current));
    const savedCurrent = numberValue(valueAtPath(saved, pair.current));
    if (
      ceiling !== undefined &&
      sentCurrent !== undefined &&
      sentCurrent > ceiling &&
      savedCurrent === ceiling
    ) {
      capped.set(pair.current, ceiling);
    }
  }
  return capped;
}
