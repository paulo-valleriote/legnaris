import type { PresetTab } from '../types';
import type { PresetConfig, PresetPiece } from './types';

export interface FieldTabDeclaration {
  readonly match: string;
  readonly prefix: boolean;
  readonly tab: string;
}

interface PieceCoverage {
  readonly paths: readonly string[];
  readonly prefixes: readonly string[];
}

function cover(
  paths: readonly (string | undefined)[],
  prefixes: readonly string[] = [],
): PieceCoverage {
  return {
    paths: paths.filter((path): path is string => path !== undefined && path !== ''),
    prefixes,
  };
}

export function piecePaths(piece: PresetPiece): PieceCoverage {
  switch (piece.kind) {
    case 'fields':
      return cover([...piece.fields.map((field) => field.path), piece.summary]);
    case 'textFields':
      return cover(piece.fields.map((field) => field.path));
    case 'statPills':
      return cover([
        ...piece.pills.flatMap((pill) => [pill.path, pill.row]),
        piece.damageBonus?.strength,
        piece.damageBonus?.size,
      ]);
    case 'pips':
      return cover([piece.count, typeof piece.max === 'string' ? piece.max : undefined]);
    case 'spellSlots':
      return cover([
        ...piece.levels.flatMap((level) => [level.count, level.max]),
        piece.pact?.count,
        piece.pact?.max,
      ]);
    case 'abilityGrid':
      return cover(
        piece.abilities.flatMap((ability) => [ability.score, ability.modifier, ability.row]),
      );
    case 'saveList':
      return cover(piece.saves.flatMap((save) => [save.proficiency, save.total, save.row]));
    case 'skillList':
      return cover(piece.skills.flatMap((skill) => [skill.rank, skill.total, skill.row]));
    case 'hitPoints':
      return cover([
        piece.current,
        typeof piece.max === 'string' ? piece.max : undefined,
        piece.temp,
      ]);
    case 'conditions':
      return cover([
        ...piece.conditions.map((condition) => condition.path),
        piece.exhaustion?.level,
        piece.exhaustion?.penalty,
      ]);
    case 'conditionsSummary':
      return cover(piece.conditions.map((condition) => condition.path));
    case 'recordTable':
      return cover([], [piece.list]);
    case 'xpBar':
      return cover([piece.level, piece.xp]);
    case 'percentSkills':
      return cover(piece.skills.map((skill) => skill.path));
    case 'weapons':
      return cover(piece.weapons.map((weapon) => weapon.path));
    case 'resetBar':
    case 'rollMode':
    case 'diceFormulas':
    case 'readout':
      return cover([]);
  }
}

export function fieldTabDeclarations(
  tabs: readonly PresetTab[],
  pieces: readonly PresetPiece[],
): readonly FieldTabDeclaration[] {
  const byKey = new Map(pieces.map((piece) => [piece.key, piece]));
  const declarations: FieldTabDeclaration[] = [];
  for (const tab of tabs) {
    for (const block of tab.blocks) {
      const keys = 'sections' in block ? block.sections : block.columns.flat();
      for (const key of keys) {
        const piece = byKey.get(key);
        if (piece === undefined) {
          continue;
        }
        const coverage = piecePaths(piece);
        for (const path of coverage.paths) {
          if (path !== undefined && path !== '') {
            declarations.push({ match: path, prefix: false, tab: tab.id });
          }
        }
        for (const prefix of coverage.prefixes) {
          declarations.push({ match: prefix, prefix: true, tab: tab.id });
        }
      }
    }
  }
  return declarations;
}

export function tabsOfField(
  declarations: readonly FieldTabDeclaration[],
  path: string,
): readonly string[] {
  const tabs = new Set<string>();
  for (const declaration of declarations) {
    const hit = declaration.prefix
      ? path === declaration.match || path.startsWith(`${declaration.match}.`)
      : path === declaration.match;
    if (hit) {
      tabs.add(declaration.tab);
    }
  }
  return [...tabs];
}

export function primaryTabOf(
  declarations: readonly FieldTabDeclaration[],
  primaries: Readonly<Record<string, string>> | undefined,
  path: string,
): string | undefined {
  const tabs = tabsOfField(declarations, path);
  if (tabs.length === 0) {
    return undefined;
  }
  const primary = primaries?.[path];
  return primary !== undefined && tabs.includes(primary) ? primary : tabs[0];
}

export function headerPaths(config: PresetConfig): readonly string[] {
  return [config.header.name, config.header.subtitle].filter(
    (path): path is string => path !== undefined,
  );
}
