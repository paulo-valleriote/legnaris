import { message } from '../../../l10n/strings';
import { usePresetValue } from '../preset_context';
import { numberValue } from '../values';
import { damageBonus } from './brp';
import type { PresetDamageBonusPiece } from './types';
import './compose.css';

export function DamageBonus({ piece }: { readonly piece: PresetDamageBonusPiece }) {
  const strength = numberValue(usePresetValue(piece.strength));
  const size = numberValue(usePresetValue(piece.size));
  const total = strength === undefined || size === undefined ? undefined : strength + size;

  return (
    <ul className="lg-compose-stats" data-testid="compose-damage-bonus">
      <li className="lg-compose-stat">
        <span className="lg-compose-stat__label">{message('preset.horror.damageBonus')}</span>
        <span className="lg-compose-stat__value">
          {total === undefined ? message('sheet.play.noValue') : damageBonus(total)}
        </span>
      </li>
    </ul>
  );
}
