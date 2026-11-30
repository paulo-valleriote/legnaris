import { message } from '../../../l10n/strings';
import { InlineEdit } from '../../inline_edit';
import {
  usePresetCommit,
  usePresetContext,
  usePresetLabel,
  usePresetSchema,
  usePresetValue,
} from '../preset_context';
import { RollableValue } from '../rollable_value';
import { numberValue } from '../values';
import { brpOutcome } from './brp';
import { GroupTitle } from './group_title';
import type { PresetPercentSkillsPiece } from './types';
import './compose.css';

function PercentSkillRow({ path, section }: { readonly path: string; readonly section: string }) {
  const label = usePresetLabel(path);
  const value = numberValue(usePresetValue(path));
  const schema = usePresetSchema(path);
  const commit = usePresetCommit(path);
  const { editing } = usePresetContext();
  const text = value === undefined ? message('sheet.play.noValue') : String(value);

  return (
    <li className="lg-compose-percent-skill" data-testid={`compose-percent-${path}`}>
      <span className="lg-compose-percent-skill__name" aria-hidden="true">
        {label}
      </span>
      {editing ? (
        <InlineEdit
          className="lg-compose-percent-skill__value"
          label={label}
          path={path}
          schema={schema}
          value={value === undefined ? '' : String(value)}
          inputMode="numeric"
          onCommit={commit}
        />
      ) : (
        <RollableValue
          className="lg-compose-percent-skill__value"
          rowKey={path}
          sectionKey={section}
          label={label}
          text={text}
          allowRoll={value !== undefined}
          expression="1d100"
          verdictFor={value === undefined ? undefined : (total: number) => brpOutcome(total, value)}
        />
      )}
    </li>
  );
}

export function PercentSkills({ piece }: { readonly piece: PresetPercentSkillsPiece }) {
  if (piece.skills.length === 0) {
    return null;
  }

  return (
    <div className="lg-compose-group lg-compose-group--percent">
      <div className="lg-compose-group__header">
        <GroupTitle>{message('sheet.play.skills')}</GroupTitle>
      </div>
      <ul className="lg-compose-percent-skills" data-testid="compose-percent-skills">
        {piece.skills.map((skill) => (
          <PercentSkillRow key={skill.path} path={skill.path} section={piece.section} />
        ))}
      </ul>
    </div>
  );
}
