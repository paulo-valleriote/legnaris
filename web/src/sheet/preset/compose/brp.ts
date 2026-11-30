import type { MessageKey } from '../../../l10n/strings';

export type BrpOutcomeTone = 'critical' | 'special' | 'success' | 'failure' | 'fumble';

export interface BrpOutcome {
  readonly tone: BrpOutcomeTone;
  readonly label: MessageKey;
}

const OUTCOMES: Record<BrpOutcomeTone, MessageKey> = {
  critical: 'preset.horror.critical',
  special: 'preset.horror.special',
  success: 'preset.horror.success',
  failure: 'preset.horror.failure',
  fumble: 'preset.horror.fumble',
};

function outcome(tone: BrpOutcomeTone): BrpOutcome {
  return { tone, label: OUTCOMES[tone] };
}

export function brpOutcome(roll: number, skill: number): BrpOutcome {
  if (roll >= 99) {
    return outcome('fumble');
  }
  const target = Math.max(0, Math.trunc(skill));
  if (roll <= Math.ceil(target / 20)) {
    return outcome('critical');
  }
  if (roll <= Math.floor(target / 5)) {
    return outcome('special');
  }
  if (roll <= target) {
    return outcome('success');
  }
  return outcome('failure');
}

const DAMAGE_BONUS: readonly { readonly upTo: number; readonly label: string }[] = [
  { upTo: 12, label: '-1D6' },
  { upTo: 16, label: '-1D4' },
  { upTo: 24, label: '0' },
  { upTo: 32, label: '+1D4' },
  { upTo: 40, label: '+1D6' },
  { upTo: 56, label: '+2D6' },
  { upTo: 72, label: '+3D6' },
  { upTo: 88, label: '+4D6' },
  { upTo: 104, label: '+5D6' },
  { upTo: 120, label: '+6D6' },
  { upTo: 136, label: '+7D6' },
];

export function damageBonus(total: number): string {
  const entry = DAMAGE_BONUS.find((candidate) => total <= candidate.upTo);
  return entry === undefined ? DAMAGE_BONUS[DAMAGE_BONUS.length - 1].label : entry.label;
}
