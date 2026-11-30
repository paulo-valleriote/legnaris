import type { TemplateDetail } from '../../../api/models/template';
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
import { numberValue, textValue } from '../values';
import { brpOutcome } from './brp';
import { GroupTitle } from './group_title';
import type { PresetWeaponsPiece } from './types';
import './compose.css';

const SKILL_FIELD = 'skill';

function groupLabel(template: TemplateDetail, path: string): string | undefined {
  const [section, key] = path.split('.');
  const node = template.fields[section];
  if (node === undefined || node.kind !== 'group' || key === undefined) {
    return undefined;
  }
  const child = node.children[key];
  return child !== undefined && child.kind === 'group' ? child.label : undefined;
}

function WeaponField({ path, section }: { readonly path: string; readonly section: string }) {
  const label = usePresetLabel(path);
  const raw = usePresetValue(path);
  const schema = usePresetSchema(path);
  const commit = usePresetCommit(path);
  const { editing } = usePresetContext();
  const isSkill = path.endsWith(`.${SKILL_FIELD}`);
  const skill = numberValue(raw);

  if (editing) {
    return (
      <span className="lg-compose-weapon__field">
        <span className="lg-compose-weapon__label">{label}</span>
        <InlineEdit
          className="lg-compose-weapon__value"
          label={label}
          path={path}
          schema={schema}
          value={isSkill ? (skill === undefined ? '' : String(skill)) : textValue(raw)}
          inputMode={isSkill ? 'numeric' : 'text'}
          onCommit={commit}
        />
      </span>
    );
  }

  if (isSkill) {
    return (
      <span className="lg-compose-weapon__field">
        <span className="lg-compose-weapon__label">{label}</span>
        <RollableValue
          className="lg-compose-weapon__value"
          rowKey={path}
          sectionKey={section}
          label={label}
          text={skill === undefined ? message('sheet.play.noValue') : String(skill)}
          allowRoll={skill !== undefined}
          expression="1d100"
          verdictFor={skill === undefined ? undefined : (total: number) => brpOutcome(total, skill)}
        />
      </span>
    );
  }

  return (
    <span className="lg-compose-weapon__field">
      <span className="lg-compose-weapon__label">{label}</span>
      <span className="lg-compose-weapon__value">
        {textValue(raw) === '' ? message('sheet.play.noValue') : textValue(raw)}
      </span>
    </span>
  );
}

function WeaponRow({ prefix, section }: { readonly prefix: string; readonly section: string }) {
  const { template } = usePresetContext();
  const fallbackTitle = usePresetLabel(prefix);
  const title = groupLabel(template, prefix) ?? fallbackTitle;
  const name = textValue(usePresetValue(`${prefix}.name`));
  const skill = numberValue(usePresetValue(`${prefix}.skill`));
  const damage = textValue(usePresetValue(`${prefix}.damage`));
  const notes = textValue(usePresetValue(`${prefix}.notes`));
  const { editing } = usePresetContext();
  const empty =
    name === '' && damage === '' && notes === '' && (skill === undefined || skill === 0);

  if (!editing && empty) {
    return null;
  }

  return (
    <li className="lg-compose-weapon" data-testid={`compose-weapon-${prefix}`}>
      <p className="lg-compose-weapon__title">
        {editing || name === '' ? title : name}
        {editing ? null : <span className="lg-compose-weapon__badge">{title}</span>}
      </p>
      <div className="lg-compose-weapon__grid">
        {editing ? <WeaponField path={`${prefix}.name`} section={section} /> : null}
        <WeaponField path={`${prefix}.${SKILL_FIELD}`} section={section} />
        <WeaponField path={`${prefix}.damage`} section={section} />
        <WeaponField path={`${prefix}.notes`} section={section} />
      </div>
    </li>
  );
}

export function Weapons({ piece }: { readonly piece: PresetWeaponsPiece }) {
  if (piece.weapons.length === 0) {
    return null;
  }

  return (
    <div className="lg-compose-group">
      <div className="lg-compose-group__header">
        <GroupTitle>{message('preset.horror.weapons')}</GroupTitle>
      </div>
      <ul className="lg-compose-weapons" data-testid="compose-weapons">
        {piece.weapons.map((weapon) => (
          <WeaponRow key={weapon.path} prefix={weapon.path} section={piece.section} />
        ))}
      </ul>
    </div>
  );
}
