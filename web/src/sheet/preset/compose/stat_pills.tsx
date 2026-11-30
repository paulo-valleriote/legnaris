import { sectionKeyOfRow } from '../../../engine/field_grouping';
import { message } from '../../../l10n/strings';
import { usePresetLabel, usePresetValue } from '../preset_context';
import { RollableValue } from '../rollable_value';
import { numberValue } from '../values';
import { damageBonus } from './brp';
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

function StatPill({ pill }: { readonly pill: PresetStatPill }) {
  const label = usePresetLabel(pill.path);
  const value = usePresetValue(pill.path);

  return (
    <li className="lg-compose-stat">
      <span className="lg-compose-stat__label">{label}</span>
      <RollableValue
        className="lg-compose-stat__value"
        rowKey={pill.row ?? pill.path}
        sectionKey={sectionKeyOfRow(pill.path)}
        label={label}
        text={displayValue(value)}
      />
    </li>
  );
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
