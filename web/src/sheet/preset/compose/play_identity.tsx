import { useId, useState } from 'react';
import { message, messageWith } from '../../../l10n/strings';
import { useSheetNameInTrail } from '../../../shell/trail_names';
import { boundsCopy, boundsViolation, fieldBounds } from '../../field_bounds';
import { InlineEdit, useNarrowViewport } from '../../inline_edit';
import {
  usePresetCommit,
  usePresetContext,
  usePresetLabel,
  usePresetSchema,
  usePresetValue,
} from '../preset_context';
import { numberValue, textValue } from '../values';
import { FieldPanel } from './field_panel';
import { parseScore } from './scores_data';
import type { PresetHeaderIdentity, PresetHeaderLevel } from './types';
import './compose.css';

function IdentityField({ path, testId }: { readonly path: string; readonly testId?: string }) {
  const value = usePresetValue(path);
  const label = usePresetLabel(path);
  const schema = usePresetSchema(path);
  const commit = usePresetCommit(path);
  const errorId = useId();
  const numeric = schema?.type === 'number';
  const number = numberValue(value);
  const text = numeric ? (number === undefined ? '' : String(number)) : textValue(value);
  const bounds = fieldBounds(schema);
  const violation = number === undefined ? undefined : boundsViolation(number, bounds);
  const error =
    violation === undefined || bounds === undefined
      ? undefined
      : boundsCopy(label, bounds, violation);

  return (
    <div
      data-testid={testId}
      className={
        numeric
          ? 'lg-compose-identity__field lg-compose-identity__field--number'
          : 'lg-compose-identity__field'
      }
    >
      <span className="lg-compose-identity__label" aria-hidden="true">
        {label}
      </span>
      <InlineEdit
        className="lg-compose-identity__input"
        label={label}
        path={path}
        schema={schema}
        value={text}
        inputMode={numeric ? 'numeric' : 'text'}
        fallback={message('sheet.play.noValue')}
        invalid={error !== undefined}
        describedBy={error === undefined ? undefined : errorId}
        onCommit={(next) => {
          if (!numeric) {
            commit(next);
            return;
          }
          const parsed = parseScore(next);
          if (parsed !== undefined) {
            commit(parsed);
          }
        }}
      />
      {error === undefined ? null : (
        <span className="lg-field__error" id={errorId} role="alert">
          {error}
        </span>
      )}
    </div>
  );
}

export interface PlayIdentityProps {
  readonly namePath: string;
  readonly identity: PresetHeaderIdentity;
  readonly level?: PresetHeaderLevel;
}

export function PlayIdentity({ namePath, identity, level = 1 }: PlayIdentityProps) {
  const { sheet, editing } = usePresetContext();
  const inTrail = useSheetNameInTrail();
  const narrow = useNarrowViewport();
  const [panelOpen, setPanelOpen] = useState(false);
  const name = textValue(usePresetValue(namePath)) || sheet.name;
  const characterLevel = numberValue(usePresetValue(identity.level));
  const species = textValue(usePresetValue(identity.species));
  const characterClass = textValue(usePresetValue(identity.class));
  const subclass = textValue(usePresetValue(identity.subclass));
  const Heading = level === 2 ? 'h2' : 'h1';

  const lineage = [
    [species, characterClass].filter((part) => part !== '').join(' '),
    subclass === '' ? '' : messageWith('preset.identity.subclass', { subclass }),
  ]
    .filter((part) => part !== '')
    .join(' ');
  const summary = [
    characterLevel === undefined
      ? ''
      : messageWith('preset.identity.level', { level: characterLevel }),
    lineage,
  ]
    .filter((part) => part !== '')
    .join(' · ');

  const fieldsInPlace = editing && !narrow;
  const paths = [
    namePath,
    identity.class,
    identity.subclass,
    identity.species,
    identity.level,
  ] as const;

  let title = null;
  if (!inTrail) {
    title = (
      <Heading
        className={fieldsInPlace ? 'lg-visually-hidden' : 'lg-compose-identity__name'}
        data-testid="sheet-name"
      >
        {name}
      </Heading>
    );
  } else if (narrow ? name !== sheet.name : !editing) {
    title = (
      <p className="lg-compose-identity__name" aria-hidden={name === sheet.name ? true : undefined}>
        {name}
      </p>
    );
  }

  let details = null;
  if (fieldsInPlace) {
    details = (
      <div className="lg-compose-identity__fields">
        {paths.map((path) => (
          <IdentityField
            key={path}
            path={path}
            testId={path === namePath ? 'sheet-name-field' : undefined}
          />
        ))}
      </div>
    );
  } else if (editing) {
    const shown = summary === '' ? message('preset.identity.add') : summary;
    details = (
      <button
        type="button"
        className="lg-inline-edit lg-compose-identity__summary"
        aria-label={messageWith('preset.identity.edit', { summary: shown })}
        aria-haspopup="dialog"
        data-edit-path={identity.class}
        onClick={() => setPanelOpen(true)}
      >
        {shown}
      </button>
    );
  } else if (summary !== '') {
    details = <p className="lg-compose-identity__meta">{summary}</p>;
  }

  return (
    <div className="lg-compose-identity">
      {title}
      {details}
      {panelOpen ? (
        <FieldPanel
          title={message('preset.identity.panel')}
          paths={[...paths, identity.background]}
          onClose={() => setPanelOpen(false)}
        />
      ) : null}
    </div>
  );
}
