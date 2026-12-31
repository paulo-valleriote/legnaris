import { useId, useState } from 'react';
import { message } from '../../../l10n/strings';
import { InlineEdit, nameWithVisibleText, useNarrowViewport } from '../../inline_edit';
import {
  usePresetContext,
  usePresetCommit,
  usePresetLabel,
  usePresetSchema,
  usePresetValue,
} from '../preset_context';
import { RollableValue } from '../rollable_value';
import { numberValue } from '../values';
import { FieldPanel } from './field_panel';
import { formatSigned, parseScore } from './scores_data';
import { boundsCopy, boundsViolation, fieldBounds } from '../../../sheet/field_bounds';
import type { PresetAbility, PresetAbilityGridPiece } from './types';
import './compose.css';

function AbilityCell({
  ability,
  section,
  onOpenGroup,
}: {
  readonly ability: PresetAbility;
  readonly section: string;
  readonly onOpenGroup: ((path: string) => void) | undefined;
}) {
  const score = numberValue(usePresetValue(ability.score));
  const modifier = numberValue(usePresetValue(ability.modifier));
  const scoreLabel = usePresetLabel(ability.score);
  const modifierLabel = usePresetLabel(ability.modifier);
  const scoreSchema = usePresetSchema(ability.score);
  const bounds = fieldBounds(scoreSchema);
  const violation = score === undefined ? undefined : boundsViolation(score, bounds);
  const scoreErrorId = useId();
  const scoreError =
    violation === undefined || bounds === undefined
      ? undefined
      : boundsCopy(scoreLabel, bounds, violation);
  const commitScore = usePresetCommit(ability.score);
  const { editing } = usePresetContext();

  return (
    <li className="lg-compose-ability" data-testid={`compose-ability-${ability.score}`}>
      <span className="lg-compose-ability__name">{scoreLabel}</span>
      <RollableValue
        className="lg-compose-ability__modifier"
        rowKey={ability.row ?? ability.modifier}
        sectionKey={section}
        label={modifierLabel}
        text={modifier === undefined ? message('sheet.play.noValue') : formatSigned(modifier)}
        allowRoll={modifier !== undefined}
      />
      {onOpenGroup === undefined ? (
        <InlineEdit
          className="lg-compose-ability__score"
          label={scoreLabel}
          path={ability.score}
          schema={scoreSchema}
          value={score === undefined ? '' : String(score)}
          inputMode="numeric"
          locked={!editing}
          invalid={scoreError !== undefined}
          describedBy={scoreError === undefined ? undefined : scoreErrorId}
          onCommit={(text) => {
            const next = parseScore(text);
            if (next !== undefined) {
              commitScore(next);
            }
          }}
        />
      ) : (
        <button
          type="button"
          className="lg-inline-edit lg-compose-ability__score"
          aria-label={nameWithVisibleText(scoreLabel, score === undefined ? '' : String(score))}
          aria-describedby={scoreError === undefined ? undefined : scoreErrorId}
          aria-haspopup="dialog"
          data-edit-path={ability.score}
          onClick={() => onOpenGroup(ability.score)}
        >
          {score ?? message('sheet.play.noValue')}
        </button>
      )}
      {scoreError === undefined ? null : (
        <span className="lg-field__error" id={scoreErrorId} role="alert">
          {scoreError}
        </span>
      )}
    </li>
  );
}

export function AbilityGrid({ piece }: { readonly piece: PresetAbilityGridPiece }) {
  const { editing, review } = usePresetContext();
  const narrow = useNarrowViewport();
  const [panelPath, setPanelPath] = useState<string>();
  const grouped = piece.grouped === true && editing && narrow && !review;

  if (piece.abilities.length === 0) {
    return null;
  }

  return (
    <>
      <ul className="lg-compose-abilities" data-testid="compose-ability-grid">
        {piece.abilities.map((ability) => (
          <AbilityCell
            key={ability.score}
            ability={ability}
            section={piece.section}
            onOpenGroup={grouped ? setPanelPath : undefined}
          />
        ))}
      </ul>
      {panelPath === undefined ? null : (
        <FieldPanel
          title={message('preset.abilities.panel')}
          paths={piece.abilities.map((ability) => ability.score)}
          focusPath={panelPath}
          onClose={() => setPanelPath(undefined)}
        />
      )}
    </>
  );
}
