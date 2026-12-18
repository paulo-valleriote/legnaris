import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import { message } from '../l10n/strings';
import { FieldsGroup } from '../sheet/preset/compose/fields_group';
import {
  fifthCharacterConfig,
  fifthDemoCharacterConfig,
} from '../sheet/preset/compose/configs/fifth_character';
import type { PresetConfig, PresetFieldsPiece } from '../sheet/preset/compose/types';
import { fifthCharacterSheet, fifthCharacterTemplate } from './fifth_fixtures';
import { renderPreset } from './preset_fixtures';

const here = path.dirname(fileURLToPath(import.meta.url));
const compose = readFileSync(path.resolve(here, '../sheet/preset/compose/compose.css'), 'utf8');

function fieldsPiece(config: PresetConfig, key: string): PresetFieldsPiece {
  const piece = config.pieces.find(
    (candidate): candidate is PresetFieldsPiece =>
      candidate.kind === 'fields' && candidate.key === key,
  );
  if (piece === undefined) {
    throw new Error(`no fields piece ${key}`);
  }
  return piece;
}

function renderGroup(piece: PresetFieldsPiece, editing = true) {
  return renderPreset(<FieldsGroup piece={piece} />, {
    template: fifthCharacterTemplate(),
    sheet: fifthCharacterSheet(),
    editing,
  });
}

describe('the Bio progress strip and identity groups', () => {
  it('Happy path: progress holds level and the two flags, and identity no longer repeats them', () => {
    const progress = fieldsPiece(fifthCharacterConfig, 'progress');
    const identity = fieldsPiece(fifthCharacterConfig, 'identity');
    const moved = ['identity.level', 'status.heroicInspiration', 'identity.jackOfAllTrades'];
    expect(progress.bare).toBe(true);
    expect(progress.fields.map((field) => field.path)).toEqual(moved);
    expect(identity.fields.map((field) => field.path)).not.toEqual(expect.arrayContaining(moved));
  });

  it('Edge: identity keeps every other field, each in a titled group', () => {
    const identity = fieldsPiece(fifthCharacterConfig, 'identity');
    expect(identity.fields.map((field) => field.path).sort()).toEqual(
      [
        'identity.background',
        'identity.conceptNotes',
        'identity.creatureType',
        'identity.languages',
        'identity.pendingChoices',
        'identity.size',
        'identity.species',
        'identity.subclass',
        'identity.tools',
        'identity.training',
      ].sort(),
    );
    expect(identity.fields.every((field) => field.group !== undefined)).toBe(true);
  });

  it('Happy path: identity draws Origin, Proficiencies and Notes headings over their fields', () => {
    renderGroup(fieldsPiece(fifthCharacterConfig, 'identity'));
    const headings = screen.getAllByRole('heading').map((heading) => heading.textContent);
    expect(headings).toEqual([
      message('preset.fields.origin'),
      message('preset.fields.proficiencies'),
      message('preset.fields.notes'),
    ]);
    const origin = screen.getByRole('heading', { name: message('preset.fields.origin') })
      .parentElement as HTMLElement;
    expect(origin.querySelector('[data-field-path="identity.species"]')).not.toBeNull();
    expect(origin.querySelector('[data-field-path="identity.languages"]')).toBeNull();
  });

  it('Edge: the demo drops pending choices and the Notes group keeps concept notes', () => {
    renderGroup(fieldsPiece(fifthDemoCharacterConfig, 'identity'));
    const notes = screen.getByRole('heading', { name: message('preset.fields.notes') })
      .parentElement as HTMLElement;
    expect(notes.querySelector('[data-field-path="identity.pendingChoices"]')).toBeNull();
    expect(notes.querySelector('[data-field-path="identity.conceptNotes"]')).not.toBeNull();
  });

  it('Edge: a group whose fields are all missing from the template draws no heading', () => {
    renderGroup({
      kind: 'fields',
      key: 'probe',
      title: 'preset.fields.character',
      fields: [
        { path: 'identity.species', group: 'preset.fields.origin' },
        { path: 'identity.missing', group: 'preset.fields.notes' },
      ],
    });
    expect(
      screen.getByRole('heading', { name: message('preset.fields.origin'), hidden: true }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: message('preset.fields.notes'), hidden: true }),
    ).toBeNull();
  });

  it('Error: a piece with no field in the template draws nothing', () => {
    const { container } = renderGroup({
      kind: 'fields',
      key: 'probe',
      title: 'preset.fields.character',
      fields: [{ path: 'identity.missing', group: 'preset.fields.notes' }],
    });
    expect(container.querySelector('.lg-compose-fields')).toBeNull();
  });

  it('Happy path: the bare progress group is a labelled group, not a disclosure', () => {
    const { container } = renderGroup(fieldsPiece(fifthCharacterConfig, 'progress'));
    const group = screen.getByRole('group', { name: message('preset.fields.progress') });
    expect(container.querySelector('details')).toBeNull();
    expect(group.querySelector('[data-field-path="identity.level"]')).not.toBeNull();
    expect(group.querySelector('[data-field-path="status.xp"]')).toBeNull();
  });

  it('Edge: XP lives only in the XP bar, which owns its edit control', () => {
    const progress = fieldsPiece(fifthCharacterConfig, 'progress');
    const xp = fifthCharacterConfig.pieces.find((piece) => piece.kind === 'xpBar');
    expect(progress.fields.map((field) => field.path)).not.toContain('status.xp');
    expect(xp && xp.kind === 'xpBar' ? xp.xp : undefined).toBe('status.xp');
  });
});

describe('record cells in edit mode', () => {
  it('Happy path: right-aligned values belong to play mode only', () => {
    const start = compose.indexOf('> .lg-field:not(textarea) {');
    const selector = compose.slice(compose.lastIndexOf('}', start), start);
    expect(selector).toContain('.lg-preset--locked');
  });

  it('Happy path: while editing, a stacked record cell puts its label above the control', () => {
    const start = compose.indexOf('.lg-preset:not(.lg-preset--locked)');
    const rule = compose.slice(start, compose.indexOf('}', start));
    expect(rule).toMatch(/flex-direction:\s*column/);
  });

  it('Edge: features records draw as bordered cards', () => {
    const start = compose.indexOf(
      ".lg-preset__column > [data-preset-section='features'] .lg-compose-record__row",
    );
    const rule = compose.slice(start, compose.indexOf('}', start));
    expect(rule).toMatch(/border:\s*var\(--lg-size-hairline\) solid var\(--lg-color-border\)/);
  });
});
