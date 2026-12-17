import { describe, expect, it } from 'vitest';
import { buildSections } from '../engine/field_grouping';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import {
  fieldTabDeclarations,
  headerPaths,
  piecePaths,
  primaryTabOf,
  tabsOfField,
} from '../sheet/preset/compose/piece_paths';
import type { PresetPiece } from '../sheet/preset/compose/types';
import type { PresetTab } from '../sheet/preset/types';
import { fifthCharacterTemplate } from './fifth_fixtures';

const fieldPiece = (key: string, ...paths: string[]): PresetPiece => ({
  kind: 'fields',
  key,
  title: 'preset.fields.character',
  fields: paths.map((path) => ({ path })),
});

const tab = (id: string, ...sections: string[]): PresetTab => ({
  id,
  label: 'sheet.tabs.overview',
  blocks: [{ sections }],
});

describe('piecePaths', () => {
  it('Edge: a piece with no field paths declares none', () => {
    expect(piecePaths({ kind: 'rollMode', key: 'rollMode' }).paths).toEqual([]);
    expect(piecePaths({ kind: 'diceFormulas', key: 'diceFormulas' }).paths).toEqual([]);
  });

  it('Happy path: a record table declares its list as a prefix', () => {
    expect(
      piecePaths({ kind: 'recordTable', key: 'spells', list: 'spells.list' }).prefixes,
    ).toEqual(['spells.list']);
  });

  it('Happy path: a fields piece declares each field path', () => {
    expect(piecePaths(fieldPiece('identity', 'identity.level', 'identity.size')).paths).toEqual([
      'identity.level',
      'identity.size',
    ]);
  });
});

describe('fieldTabDeclarations', () => {
  it('Edge: no tabs, no declarations', () => {
    expect(fieldTabDeclarations([], [fieldPiece('a', 'a.one')])).toEqual([]);
  });

  it('Edge: a tab naming an unknown piece declares nothing for it', () => {
    expect(fieldTabDeclarations([tab('first', 'ghost')], [fieldPiece('a', 'a.one')])).toEqual([]);
  });

  it('Happy path: a split Section maps by field, one tab per field', () => {
    const pieces = [
      fieldPiece('magic', 'spellcasting.slot1.total'),
      fieldPiece('setup', 'spellcasting.saveDC', 'spellcasting.attack'),
    ];
    const declarations = fieldTabDeclarations(
      [tab('magic', 'magic'), tab('config', 'setup')],
      pieces,
    );
    expect(tabsOfField(declarations, 'spellcasting.slot1.total')).toEqual(['magic']);
    expect(tabsOfField(declarations, 'spellcasting.saveDC')).toEqual(['config']);
  });

  it('Error: a path declared in two tabs resolves to both', () => {
    const pieces = [fieldPiece('a', 'shared.path'), fieldPiece('b', 'shared.path')];
    const declarations = fieldTabDeclarations([tab('first', 'a'), tab('second', 'b')], pieces);
    expect(tabsOfField(declarations, 'shared.path')).toEqual(['first', 'second']);
  });

  it('Edge: an unknown path resolves to no tab', () => {
    const declarations = fieldTabDeclarations([tab('first', 'a')], [fieldPiece('a', 'a.one')]);
    expect(tabsOfField(declarations, 'ghost.path')).toEqual([]);
  });

  it('Happy path: a record table prefix covers its list rows', () => {
    const declarations = fieldTabDeclarations(
      [tab('magic', 'spells')],
      [{ kind: 'recordTable', key: 'spells', list: 'spells.list' }],
    );
    expect(tabsOfField(declarations, 'spells.list.abc.name')).toEqual(['magic']);
    expect(tabsOfField(declarations, 'spells.listing')).toEqual([]);
  });
});

describe('primaryTabOf', () => {
  const declarations = fieldTabDeclarations(
    [tab('overview', 'a'), tab('config', 'b')],
    [fieldPiece('a', 'shared.path'), fieldPiece('b', 'shared.path')],
  );

  it('Edge: an unknown path has no primary tab', () => {
    expect(primaryTabOf(declarations, { 'shared.path': 'config' }, 'ghost')).toBeUndefined();
  });

  it('Happy path: the declared primary wins over tab order', () => {
    expect(primaryTabOf(declarations, { 'shared.path': 'config' }, 'shared.path')).toBe('config');
  });

  it('Error: a primary that is not one of the path tabs falls back to the first tab', () => {
    expect(primaryTabOf(declarations, { 'shared.path': 'bio' }, 'shared.path')).toBe('overview');
  });
});

describe('5E template field coverage', () => {
  const template = fifthCharacterTemplate();
  const declarations = fieldTabDeclarations(
    fifthCharacterConfig.tabs ?? [],
    fifthCharacterConfig.pieces,
  );
  const primaries = fifthCharacterConfig.fieldTabPrimaries ?? {};
  const unrendered = fifthCharacterConfig.unrenderedFields ?? [];
  const header = new Set(headerPaths(fifthCharacterConfig));
  const leaves = buildSections(template.fields).flatMap((section) =>
    section.leaves.map((leaf) => leaf.path),
  );
  const templatePaths = new Set(leaves);
  const tabsByPath = (path: string) => tabsOfField(declarations, path);

  it('Happy path: every rendered template field has a tab, and every mirror has a declared primary tab in its tabs', () => {
    const problems = leaves
      .filter((path) => !header.has(path) && !unrendered.includes(path))
      .flatMap((path) => {
        const tabs = tabsByPath(path);
        if (tabs.length === 0) {
          return [`${path}: no tab`];
        }
        if (tabs.length === 1) {
          return [];
        }
        const primary = primaries[path];
        return primary === undefined
          ? [`${path}: mirrored in ${tabs.join(' + ')} without a primary`]
          : tabs.includes(primary)
            ? []
            : [`${path}: primary ${primary} is not one of ${tabs.join(' + ')}`];
      });
    expect(problems).toEqual([]);
  });

  it('Edge: a primary tab is declared only for a mirrored path', () => {
    const stale = Object.keys(primaries).filter((path) => tabsByPath(path).length < 2);
    expect(stale).toEqual([]);
  });

  it('Error: the unrendered list names only template paths that no tab renders', () => {
    const missing = unrendered.filter((path) => !templatePaths.has(path));
    const rendered = unrendered.filter((path) => tabsByPath(path).length > 0);
    expect({ missing, rendered }).toEqual({ missing: [], rendered: [] });
  });
});
