import { message } from '../../../l10n/strings';
import { usePresetLabel, usePresetValue } from '../preset_context';
import { numberValue, textValue } from '../values';
import type { PresetReadoutPiece } from './types';
import './compose.css';

function ReadoutItem({ path }: { readonly path: string }) {
  const label = usePresetLabel(path);
  const value = usePresetValue(path);
  const number = numberValue(value);
  const text = number === undefined ? textValue(value) : String(number);

  return (
    <div className="lg-compose-readout__item">
      <dt className="lg-compose-readout__label">{label}</dt>
      <dd className="lg-compose-readout__value">
        {text === '' ? message('sheet.play.noValue') : text}
      </dd>
    </div>
  );
}

export function Readout({ piece }: { readonly piece: PresetReadoutPiece }) {
  if (piece.items.length === 0) {
    return null;
  }

  return (
    <dl className="lg-compose-readout" data-testid="compose-readout">
      {piece.items.map((item) => (
        <ReadoutItem key={item.path} path={item.path} />
      ))}
    </dl>
  );
}
