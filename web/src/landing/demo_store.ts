import type { Sheet } from '../api/models/sheet';
import { valueAtPath } from '../api/models/sheet';
import type { FieldSchema, TemplateDetail } from '../api/models/template';
import { isPlainObject } from '../api/parse';
import { setPathValue, seedFromSheet, mergeCascade, seedValue } from '../engine/sheet_defaults';
import {
  isRecordPositionPath,
  listInfoAtPath,
  newRecordID,
  orderedRecords,
  parseRecordRowKey,
  recordFieldSchema,
  recordRowKey,
} from '../engine/row_identity';
import { fieldDisplayName, lastSegment } from '../engine/field_grouping';
import { boundsCopy, boundsViolation, fieldBounds } from '../sheet/field_bounds';
import { capHitPoints } from '../sheet/hit_points_cap';
import type { DiceTarget, SheetEditState, SheetEditStore } from '../sheet/sheet_edit';
import {
  canPreview,
  canSave,
  createRollingWindow,
  editableLeafPaths,
  isDicePending,
} from '../sheet/sheet_edit';

const EMPTY_DICE = { section: {}, row: {} };

function readPath(data: Record<string, unknown>, path: string): unknown {
  try {
    return valueAtPath(data, path);
  } catch {
    return undefined;
  }
}

function cloneTree(value: unknown): unknown {
  if (Array.isArray(value)) {
    return value.map(cloneTree);
  }
  if (isPlainObject(value)) {
    const copy: Record<string, unknown> = {};
    for (const [key, child] of Object.entries(value)) {
      copy[key] = cloneTree(child);
    }
    return copy;
  }
  return value;
}

export type DemoDerivation = (data: Record<string, unknown>) => ReadonlyMap<string, number>;

function applyDerived(data: Record<string, unknown>, derive: DemoDerivation): void {
  for (const [path, value] of derive(data)) {
    setPathValue(data, path, value);
  }
}

function withDerived(
  seed: Record<string, unknown>,
  derive: DemoDerivation,
): Record<string, unknown> {
  const derived = cloneTree(seed) as Record<string, unknown>;
  applyDerived(derived, derive);
  return derived;
}

export function createDemoEditStore(
  template: TemplateDetail,
  sheet: Sheet,
  derive: DemoDerivation,
): SheetEditStore {
  const editable = editableLeafPaths(template.fields);
  const schemaForPath = (path: string): FieldSchema | undefined =>
    editable.get(path) ?? recordFieldSchema(template.fields, path);
  const isWritablePath = (path: string): boolean =>
    editable.has(path) ||
    recordFieldSchema(template.fields, path)?.isEditable === true ||
    parseRecordRowKey(template.fields, path) !== undefined ||
    isRecordPositionPath(template.fields, path);
  const seeded = withDerived(seedFromSheet(template.fields, sheet.data), derive);
  const seededDice = sheet.dice ?? EMPTY_DICE;
  const saveWindow = createRollingWindow(() => Date.now(), Number.POSITIVE_INFINITY);
  const previewWindow = createRollingWindow(() => Date.now(), Number.POSITIVE_INFINITY);

  let state: SheetEditState = {
    defaults: seeded,
    data: cloneTree(seeded) as Record<string, unknown>,
    editedPaths: new Set<string>(),
    invalidPaths: new Map<string, string>(),
    savedDice: seededDice,
    dice: seededDice,
    isSaving: false,
    justSaved: false,
    saveError: undefined,
    revision: 0,
    previewedRevision: undefined,
    previewMarks: undefined,
    isPreviewing: false,
    previewError: undefined,
    saveWindow,
    previewWindow,
  };

  const listeners = new Set<() => void>();
  const pathListeners = new Map<string, Set<() => void>>();
  const marksListeners = new Set<() => void>();

  const commit = (next: SheetEditState): void => {
    const previous = state;
    state = next;
    for (const [path, pathSubscribers] of pathListeners) {
      if (!Object.is(readPath(previous.data, path), readPath(next.data, path))) {
        for (const listener of [...pathSubscribers]) {
          listener();
        }
      }
    }
    if (previous.previewMarks !== next.previewMarks) {
      for (const listener of [...marksListeners]) {
        listener();
      }
    }
    for (const listener of [...listeners]) {
      listener();
    }
  };

  const applyWrites = (writes: ReadonlyMap<string, unknown>): void => {
    const effective = new Map<string, unknown>();
    for (const [path, value] of writes) {
      if (!isWritablePath(path) || Object.is(readPath(state.data, path), value)) {
        continue;
      }
      effective.set(path, value);
    }
    if (effective.size === 0) {
      return;
    }

    const data = cloneTree(state.data) as Record<string, unknown>;
    const editedPaths = new Set(state.editedPaths);
    for (const [path, value] of effective) {
      setPathValue(data, path, value);
      if (Object.is(readPath(data, path), readPath(state.defaults, path))) {
        editedPaths.delete(path);
      } else {
        editedPaths.add(path);
      }
    }

    const invalidPaths = new Map(state.invalidPaths);
    for (const path of effective.keys()) {
      const schema = schemaForPath(path);
      const bounds = fieldBounds(schema);
      const violation = boundsViolation(readPath(data, path), bounds);
      if (schema === undefined || bounds === undefined || violation === undefined) {
        invalidPaths.delete(path);
      } else {
        invalidPaths.set(
          path,
          boundsCopy(fieldDisplayName(lastSegment(path), schema), bounds, violation),
        );
      }
    }

    // The demo applies the server's hit point rule: a current value above the maximum becomes the maximum.
    // The notice describes the latest write only.
    const capped = capHitPoints(data);

    commit({
      ...state,
      data,
      editedPaths,
      invalidPaths,
      capped,
      revision: state.revision + 1,
      previewMarks: undefined,
    });
  };

  const pendingDelta = (current: SheetEditState): Record<string, unknown> => {
    const delta: Record<string, unknown> = {};
    for (const path of current.editedPaths) {
      if (
        isWritablePath(path) &&
        !Object.is(readPath(current.data, path), readPath(current.defaults, path))
      ) {
        setPathValue(delta, path, readPath(current.data, path));
      }
    }
    return delta;
  };

  const pendingDice = (current: SheetEditState) =>
    isDicePending(current) ? current.dice : undefined;

  const withDiceEntry = (
    overrides: Readonly<Record<string, string | null>>,
    key: string,
    expression: string | null | undefined,
  ): Record<string, string | null> => {
    const next = { ...overrides };
    if (expression === undefined) {
      delete next[key];
    } else {
      next[key] = expression;
    }
    return next;
  };

  const sameDiceEntry = (
    overrides: Readonly<Record<string, string | null>>,
    key: string,
    expression: string | null | undefined,
  ): boolean =>
    expression === undefined
      ? !Object.hasOwn(overrides, key)
      : Object.hasOwn(overrides, key) && overrides[key] === expression;

  return {
    getState: () => state,
    getPendingDelta: () => pendingDelta(state),
    getPendingDice: () => pendingDice(state),

    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },

    subscribePath: (path, listener) => {
      let subscribers = pathListeners.get(path);
      if (subscribers === undefined) {
        subscribers = new Set();
        pathListeners.set(path, subscribers);
      }
      subscribers.add(listener);
      return () => {
        subscribers.delete(listener);
        if (subscribers.size === 0) {
          pathListeners.delete(path);
        }
      };
    },

    subscribeMarks: (listener) => {
      marksListeners.add(listener);
      return () => {
        marksListeners.delete(listener);
      };
    },

    setPath: (path, value) => {
      applyWrites(new Map([[path, value]]));
    },

    addRecord: (listPath) => {
      const list = listInfoAtPath(template.fields, listPath);
      if (list === undefined) {
        return undefined;
      }
      const existing = orderedRecords(listPath, state.data);
      if (existing.length >= list.capacity) {
        return undefined;
      }
      const recordID = newRecordID();
      const nextPosition =
        existing.reduce(
          (highest, entry) =>
            Number.isFinite(entry.position) ? Math.max(highest, entry.position) : highest,
          0,
        ) + 1;
      const writes = new Map<string, unknown>();
      writes.set(`${listPath}.${recordID}.position`, nextPosition);
      for (const [name, schema] of Object.entries(list.shape)) {
        if (schema.isEditable) {
          writes.set(`${listPath}.${recordID}.${name}`, seedValue(schema));
        }
      }
      applyWrites(writes);
      const prefix = `${listPath}.${recordID}.`;
      const derived = new Map<string, unknown>();
      for (const [path, value] of derive(state.data)) {
        if (path.startsWith(prefix)) {
          derived.set(path, value);
        }
      }
      if (derived.size > 0) {
        const data = cloneTree(state.data) as Record<string, unknown>;
        for (const [path, value] of derived) {
          setPathValue(data, path, value);
        }
        commit({ ...state, data, revision: state.revision + 1, previewMarks: undefined });
      }
      return recordID;
    },

    removeRecord: (listPath, recordID) => {
      const exists = orderedRecords(listPath, state.data).some((entry) => entry.id === recordID);
      if (!exists) {
        return;
      }
      applyWrites(new Map([[recordRowKey(listPath, recordID), null]]));
    },

    moveRecord: (listPath, recordID, direction) => {
      const order = orderedRecords(listPath, state.data).map((entry) => entry.id);
      const from = order.indexOf(recordID);
      const to = from + direction;
      if (from < 0 || to < 0 || to >= order.length) {
        return undefined;
      }
      const next = [...order];
      next[from] = order[to];
      next[to] = order[from];
      const writes = new Map<string, unknown>();
      next.forEach((id, index) => {
        writes.set(`${listPath}.${id}.position`, index + 1);
      });
      applyWrites(writes);
      return to + 1;
    },

    setExclusive: (selected, siblings) => {
      const writes = new Map<string, unknown>();
      for (const sibling of siblings) {
        writes.set(sibling, sibling === selected ? 1 : 0);
      }
      applyWrites(writes);
    },

    applyReset: (cascade) => {
      const data = mergeCascade(state.data, cascade);
      applyDerived(data, derive);
      commit({
        ...state,
        data,
        defaults: mergeCascade(state.defaults, cascade),
        revision: state.revision + 1,
        previewedRevision: undefined,
        previewMarks: undefined,
      });
    },

    refresh: () => Promise.resolve(),

    setDice: (target: DiceTarget, key, expression) => {
      const current = target === 'row' ? state.dice.row : state.dice.section;
      if (sameDiceEntry(current, key, expression)) {
        return;
      }
      const next = withDiceEntry(current, key, expression);
      commit({
        ...state,
        dice: target === 'row' ? { ...state.dice, row: next } : { ...state.dice, section: next },
      });
    },

    save: async () => {
      if (!canSave(state)) {
        return;
      }
      saveWindow.record();
      const saved = cloneTree(state.data) as Record<string, unknown>;
      applyDerived(saved, derive);
      const capped = capHitPoints(saved);
      commit({
        ...state,
        data: saved,
        capped,
        defaults: cloneTree(saved) as Record<string, unknown>,
        editedPaths: new Set<string>(),
        invalidPaths: new Map<string, string>(),
        savedDice: state.dice,
        isSaving: false,
        saveError: undefined,
        saveErrorKind: undefined,
        previewMarks: undefined,
      });
    },

    preview: async () => {
      if (!canPreview(state)) {
        return;
      }
      previewWindow.record();
      const next = cloneTree(state.data) as Record<string, unknown>;
      applyDerived(next, derive);
      // The derived maximum can fall on preview, so the ceiling runs after it, as the server does.
      const capped = capHitPoints(next);
      const recalculated = new Set<string>();
      for (const path of derive(state.data).keys()) {
        if (!Object.is(readPath(state.data, path), readPath(next, path))) {
          recalculated.add(path);
        }
      }
      commit({
        ...state,
        data: next,
        capped,
        isPreviewing: false,
        previewedRevision: state.revision,
        previewMarks: { modified: new Set(state.editedPaths), recalculated },
        previewError: undefined,
        previewErrorKind: undefined,
      });
    },

    restore: async () => undefined,

    discard: () => {
      commit({
        ...state,
        data: cloneTree(state.defaults) as Record<string, unknown>,
        editedPaths: new Set<string>(),
        invalidPaths: new Map<string, string>(),
        dice: state.savedDice,
        revision: state.revision + 1,
        previewedRevision: undefined,
        previewMarks: undefined,
        saveError: undefined,
        saveErrorKind: undefined,
        previewError: undefined,
        previewErrorKind: undefined,
      });
    },

    dispose: () => undefined,
  };
}
