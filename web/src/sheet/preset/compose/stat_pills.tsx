import { sectionKeyOfRow } from '../../../engine/field_grouping';
import { message } from '../../../l10n/strings';
import { usePresetLabel, usePresetValue } from '../preset_context';
import { RollableValue } from '../rollable_value';
import { numberValue } from '../values';
import { damageBonus } from './brp';
import { challengeRatingText } from './challenge_rating';
import type { PresetStatPill, PresetStatPillsPiece } from './types';
import './compose.css';

function displayValue(value: unknown): string {
  if (value === null || value === undefined || value === '') {
    return message('sheet.play.noValue');
  }
  if (typeof value === 'string') {
    return value;
  }
  if (typeof value === 'number' && Number.isFinite(value)) {
    return String(value);
  }
  if (typeof value === 'boolean') {
    return value ? 'true' : 'false';
  }
  return message('sheet.play.noValue');
}

function pillText(pill: PresetStatPill, value: unknown): string {
  const number = numberValue(value);
  if (pill.format === 'challengeRating' && number !== undefined) {
    return challengeRatingText(number);
  }
  return displayValue(value);
}

function VisibleStatPill({ pill }: { readonly pill: PresetStatPill }) {
  const label = usePresetLabel(pill.path);
  const value = usePresetValue(pill.path);

  return (
    <li className="lg-compose-stat">
      <span className="lg-compose-stat__label">
        {pill.label === undefined ? label : message(pill.label)}
      </span>
      <RollableValue
        className="lg-compose-stat__value"
        rowKey={pill.row ?? pill.path}
        sectionKey={sectionKeyOfRow(pill.path)}
        label={label}
        text={pillText(pill, value)}
      />
    </li>
  );
}

function StatPill({ pill }: { readonly pill: PresetStatPill }) {
  const entered = usePresetValue(pill.showWhenEntered ?? pill.path);
  if (pill.showWhenEntered !== undefined && !((numberValue(entered) ?? 0) > 0)) {
    return null;
  }

  return <VisibleStatPill pill={pill} />;
}

function DamageBonusPill({
  bonus,
}: {
  readonly bonus: NonNullable<PresetStatPillsPiece['damageBonus']>;
}) {
  const strength = numberValue(usePresetValue(bonus.strength));
  const size = numberValue(usePresetValue(bonus.size));
  const total = strength === undefined || size === undefined ? undefined : strength + size;

  return (
    <li className="lg-compose-stat" data-testid="compose-damage-bonus">
      <span className="lg-compose-stat__label">{message('preset.horror.damageBonus')}</span>
      <span className="lg-compose-stat__value">
        {total === undefined ? message('sheet.play.noValue') : damageBonus(total)}
      </span>
    </li>
  );
}

export function StatPills({ piece }: { readonly piece: PresetStatPillsPiece }) {
  if (piece.pills.length === 0 && piece.damageBonus === undefined) {
    return null;
  }

  return (
    <ul className="lg-compose-stats" data-testid="compose-stat-pills">
      {piece.pills.map((pill) => (
        <StatPill key={pill.path} pill={pill} />
      ))}
      {piece.damageBonus === undefined ? null : <DamageBonusPill bonus={piece.damageBonus} />}
    </ul>
  );
}
