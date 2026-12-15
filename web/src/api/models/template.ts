import { parseDiceDefaults, type DiceDefaults } from './dice';
import { isTemplateLicense } from './license';
import type { TemplateLicense } from './license';
import { SHEET_KINDS } from './plan';
import type { SheetKind } from './plan';
import {
  drift,
  isPlainObject,
  optionalBoolean,
  optionalString,
  requireBoolean,
  requireString,
  requireNumber,
} from '../parse';

export interface AggregateSchema {
  readonly list: string;
  readonly field: string;
  readonly op: 'sum' | 'count';
}

export interface FieldSchema {
  readonly type: string;
  readonly label: string;
  readonly formula?: string;
  readonly dependsOn?: readonly (readonly string[])[];
  readonly isEditable: boolean;
  readonly defaultValue: number | string;
  readonly exclusiveGroup?: string;
  readonly optionLabel?: string;
  readonly columnLabel?: string;
  readonly flag?: boolean;
  readonly maxLength?: number;
  readonly min?: number;
  readonly max?: number;
  readonly integer?: boolean;
  readonly allowed?: readonly number[];
  readonly aggregate?: AggregateSchema;
}

export interface LeafNode {
  readonly kind: 'leaf';
  readonly schema: FieldSchema;
}

export interface GroupNode {
  readonly kind: 'group';
  readonly children: Record<string, FieldNode>;
  readonly label?: string;
  readonly columns?: readonly string[];
}

export interface ListSchema {
  readonly label: string;
  readonly columns?: readonly string[];
  readonly capacity: number;
  readonly shape: Record<string, LeafNode>;
  readonly dice?: string;
  readonly notD20?: boolean;
}

export interface ListNode {
  readonly kind: 'list';
  readonly list: ListSchema;
}

export type FieldNode = LeafNode | GroupNode | ListNode;

export interface ResetAssignment {
  readonly target: string;
  readonly expression: string;
  readonly filter?: string;
}

export interface ResetAction {
  readonly id: string;
  readonly label: string;
  readonly assignments: readonly ResetAssignment[];
}

export interface GameSystemNotice {
  readonly label: string;
  readonly path: string;
}

export interface GameSystem {
  readonly id: string;
  readonly name: string;
  readonly compatibilityLabel: string;
  readonly notice: GameSystemNotice;
}

export interface TemplateDetail {
  readonly id: string;
  readonly name: string;
  readonly license?: TemplateLicense;
  readonly kinds: readonly SheetKind[];
  readonly gameSystem?: GameSystem;
  readonly fields: Record<string, FieldNode>;
  readonly default: boolean;
  readonly dice?: DiceDefaults;
  readonly actions?: readonly ResetAction[];
}

export type TemplateSummary = TemplateDetail;

function parseDependsOn(value: unknown): readonly (readonly string[])[] | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }

  if (!Array.isArray(value)) {
    throw drift('template field "depends_on" is not a list');
  }

  return value.map((dependency) => {
    if (!Array.isArray(dependency)) {
      throw drift('template field "depends_on" holds a malformed dependency');
    }

    const segments: string[] = [];
    for (const segment of dependency) {
      if (typeof segment !== 'string') {
        throw drift('template field "depends_on" holds a non-string path segment');
      }
      segments.push(segment);
    }
    return segments;
  });
}

function optionalNumberList(
  source: Record<string, unknown>,
  key: string,
): readonly number[] | undefined {
  const raw = source[key];
  if (raw === undefined || raw === null) {
    return undefined;
  }
  if (
    !Array.isArray(raw) ||
    raw.some((entry) => typeof entry !== 'number' || !Number.isFinite(entry))
  ) {
    throw drift(`template field "${key}" is not a list of numbers`);
  }
  return raw as number[];
}

function optionalNumber(source: Record<string, unknown>, key: string): number | undefined {
  const raw = source[key];
  if (raw === undefined || raw === null) {
    return undefined;
  }
  if (typeof raw !== 'number' || !Number.isFinite(raw)) {
    throw drift(`template field "${key}" is not a number`);
  }
  return raw;
}

function parseAggregate(value: unknown): AggregateSchema | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }
  if (!isPlainObject(value)) {
    throw drift('template aggregate is not an object');
  }
  const op = requireString(value, 'op');
  if (op !== 'sum' && op !== 'count') {
    throw drift('template aggregate op is neither sum nor count');
  }
  return { list: requireString(value, 'list'), field: requireString(value, 'field'), op };
}

function parseFieldSchema(value: unknown): FieldSchema {
  if (!isPlainObject(value)) {
    throw drift('template leaf schema is not an object');
  }

  return {
    type: requireString(value, 'type'),
    label: requireString(value, 'label'),
    isEditable: requireBoolean(value, 'is_editable'),
    defaultValue: requireNumber(value, 'default'),
    formula: optionalString(value, 'formula'),
    dependsOn: parseDependsOn(value['depends_on']),
    exclusiveGroup: optionalString(value, 'exclusive_group'),
    optionLabel: optionalString(value, 'option_label'),
    columnLabel: optionalString(value, 'column_label'),
    flag: optionalBoolean(value, 'flag'),
    min: optionalNumber(value, 'min'),
    max: optionalNumber(value, 'max'),
    integer: optionalBoolean(value, 'integer'),
    allowed: optionalNumberList(value, 'allowed'),
    aggregate: parseAggregate(value['aggregate']),
    ...(value['max_length'] === undefined || value['max_length'] === null
      ? {}
      : { maxLength: requireNumber(value, 'max_length') }),
  };
}

function parseColumns(value: unknown): readonly string[] | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }

  if (!Array.isArray(value)) {
    throw drift('template group "columns" is not a list');
  }

  const columns: string[] = [];
  for (const column of value) {
    if (typeof column !== 'string') {
      throw drift('template group "columns" holds a non-string entry');
    }
    columns.push(column);
  }
  return columns;
}

function parseListShape(value: unknown): Record<string, LeafNode> {
  const group = parseFieldGroup(value);
  const shape: Record<string, LeafNode> = {};
  for (const [key, node] of Object.entries(group)) {
    if (node.kind !== 'leaf') {
      throw drift('template list shape holds a node that is not a leaf');
    }
    shape[key] = node;
  }
  return shape;
}

function parseListSchema(value: unknown): ListSchema {
  if (!isPlainObject(value)) {
    throw drift('template list is not an object');
  }

  const dice = optionalString(value, 'dice');
  return {
    label: requireString(value, 'label'),
    columns: parseColumns(value['columns']),
    capacity: requireNumber(value, 'capacity'),
    shape: parseListShape(value['shape']),
    ...(dice === undefined ? {} : { dice }),
    ...(value['not_d20'] === true ? { notD20: true } : {}),
  };
}

function parseFieldNode(value: unknown): FieldNode {
  if (!isPlainObject(value)) {
    throw drift('template field node is not an object');
  }

  if (value['schema'] !== undefined && value['schema'] !== null) {
    return { kind: 'leaf', schema: parseFieldSchema(value['schema']) };
  }

  if (value['list'] !== undefined && value['list'] !== null) {
    return { kind: 'list', list: parseListSchema(value['list']) };
  }

  if (value['children'] !== undefined && value['children'] !== null) {
    return {
      kind: 'group',
      children: parseFieldGroup(value['children']),
      label: optionalString(value, 'label'),
      columns: parseColumns(value['columns']),
    };
  }

  throw drift('template field node carries neither a schema, children nor a list');
}

function parseFieldGroup(value: unknown): Record<string, FieldNode> {
  if (!isPlainObject(value)) {
    throw drift('template field group "children" is not an object');
  }

  const nodes: Record<string, FieldNode> = {};
  for (const key of Object.keys(value)) {
    nodes[key] = parseFieldNode(value[key]);
  }
  return nodes;
}

function parseKinds(value: unknown): readonly SheetKind[] {
  if (value === undefined) {
    return [];
  }

  if (!Array.isArray(value)) {
    throw drift('template "kinds" is not a list');
  }

  const kinds: SheetKind[] = [];
  for (const entry of value) {
    if (typeof entry !== 'string') {
      throw drift('template "kinds" holds a non-string entry');
    }
    const match = SHEET_KINDS.find((kind) => kind === entry);
    if (match === undefined) {
      throw drift('template "kinds" holds an unknown kind');
    }
    kinds.push(match);
  }
  return kinds;
}

function parseResetAssignments(value: unknown): readonly ResetAssignment[] {
  if (!Array.isArray(value)) {
    throw drift('template action "assignments" is not a list');
  }

  return value.map((entry) => {
    if (!isPlainObject(entry)) {
      throw drift('template action "assignments" holds a malformed assignment');
    }
    const filter = optionalString(entry, 'filter');
    return {
      target: requireString(entry, 'target'),
      expression: requireString(entry, 'expression'),
      ...(filter === undefined ? {} : { filter }),
    };
  });
}

function isSameOriginPath(path: string): boolean {
  if (!path.startsWith('/') || path.startsWith('//')) {
    return false;
  }

  for (const character of path) {
    const code = character.codePointAt(0) ?? 0;
    if (character === '\\' || code < 0x20 || code === 0x7f) {
      return false;
    }
  }

  return true;
}

function parseGameSystem(value: unknown): GameSystem | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }

  if (!isPlainObject(value)) {
    throw drift('template "game_system" is not an object');
  }

  const notice = value['notice'];
  if (!isPlainObject(notice)) {
    throw drift('template "game_system.notice" is not an object');
  }

  const path = requireString(notice, 'path');
  if (!isSameOriginPath(path)) {
    throw drift('template "game_system.notice.path" is not a same-origin path');
  }

  return {
    id: requireString(value, 'id'),
    name: requireString(value, 'name'),
    compatibilityLabel: requireString(value, 'compatibility_label'),
    notice: {
      label: requireString(notice, 'label'),
      path,
    },
  };
}

function parseResetActions(value: unknown): readonly ResetAction[] | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }

  if (!Array.isArray(value)) {
    throw drift('template "actions" is not a list');
  }

  return value.map((entry) => {
    if (!isPlainObject(entry)) {
      throw drift('template "actions" holds a malformed action');
    }
    return {
      id: requireString(entry, 'id'),
      label: requireString(entry, 'label'),
      assignments: parseResetAssignments(entry['assignments']),
    };
  });
}

function parseLicense(value: unknown): TemplateLicense | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }

  if (typeof value !== 'string' || !isTemplateLicense(value)) {
    throw drift('template "license" is not a known license');
  }

  return value;
}

function parseTemplate(value: unknown): TemplateDetail {
  if (!isPlainObject(value)) {
    throw drift('template payload is not an object');
  }

  if (!isPlainObject(value['fields'])) {
    throw drift('template "fields" is not an object');
  }

  return {
    id: requireString(value, 'id'),
    name: requireString(value, 'name'),
    license: parseLicense(value['license']),
    kinds: parseKinds(value['kinds']),
    gameSystem: parseGameSystem(value['game_system']),
    default: requireBoolean(value, 'default'),
    fields: parseFieldGroup(value['fields']),
    dice: parseDiceDefaults(value['dice']),
    actions: parseResetActions(value['actions']),
  };
}

export function parseTemplateDetail(payload: unknown): TemplateDetail {
  return parseTemplate(payload);
}

export function parseTemplateCatalog(payload: unknown): TemplateSummary[] {
  if (!Array.isArray(payload)) {
    throw drift('template catalog payload is not a list');
  }

  return payload.map((entry) => parseTemplate(entry));
}
