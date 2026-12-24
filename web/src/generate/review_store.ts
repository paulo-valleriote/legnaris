import type { ApiClient } from '../api/client';
import { valueAtPath } from '../api/models/sheet';
import type { FieldNode, TemplateDetail } from '../api/models/template';
import { listInfos, orderedRecords } from '../engine/row_identity';
import { setPathValue } from '../engine/sheet_defaults';
import type { SheetStore } from '../library/sheet_store';
import { createSheetEditStore, editableLeafPaths } from '../sheet/sheet_edit';
import type { RecordEditStore } from '../sheet/sheet_edit';
import { previewDelay } from './generation_flow';

export interface ReviewStoreDeps {
  readonly client: ApiClient;
  readonly now?: () => number;
  readonly schedule?: (callback: () => void, delayMs: number) => () => void;
}

export interface ReviewStore extends RecordEditStore {
  subscribePreview(listener: () => void): () => void;
  previewFailed(): boolean;
  dispose(): void;
}

const NO_DRAFTS: SheetStore = {
  readSheet: async () => null,
  putSheet: async () => undefined,
  deleteSheet: async () => undefined,
  readDraft: async () => null,
  writeDraft: async () => undefined,
  deleteDraft: async () => undefined,
  readLayoutDraft: async () => null,
  writeLayoutDraft: async () => undefined,
  deleteLayoutDraft: async () => undefined,
  clearAll: async () => undefined,
};

function readValue(data: Record<string, unknown>, path: string): unknown {
  try {
    return valueAtPath(data, path);
  } catch {
    return undefined;
  }
}

export function reviewPayload(
  fields: Record<string, FieldNode>,
  data: Record<string, unknown>,
): Record<string, unknown> {
  const payload: Record<string, unknown> = {};
  for (const path of editableLeafPaths(fields).keys()) {
    const value = readValue(data, path);
    if (value !== undefined) {
      setPathValue(payload, path, value);
    }
  }
  for (const list of listInfos(fields)) {
    for (const record of orderedRecords(list.path, data)) {
      const base = `${list.path}.${record.id}`;
      const position = readValue(data, `${base}.position`);
      if (typeof position === 'number' && Number.isFinite(position)) {
        setPathValue(payload, `${base}.position`, position);
      }
      for (const [name, schema] of Object.entries(list.shape)) {
        if (!schema.isEditable) {
          continue;
        }
        const value = readValue(data, `${base}.${name}`);
        if (value !== undefined) {
          setPathValue(payload, `${base}.${name}`, value);
        }
      }
    }
  }
  return payload;
}

function editablePathMatcher(fields: Record<string, FieldNode>): (path: string) => boolean {
  const leaves = editableLeafPaths(fields);
  const records = listInfos(fields).map((list) => ({
    depth: list.path.split('.').length + 2,
    prefix: `${list.path}.`,
    names: new Set(
      Object.entries(list.shape)
        .filter(([, schema]) => schema.isEditable)
        .map(([name]) => name),
    ),
  }));
  return (path) =>
    leaves.has(path) ||
    records.some(
      (record) =>
        path.startsWith(record.prefix) &&
        path.split('.').length === record.depth &&
        record.names.has(path.slice(path.lastIndexOf('.') + 1)),
    );
}

function dropEditable(
  cascade: Record<string, unknown>,
  prefix: string,
  isEditable: (path: string) => boolean,
): Record<string, unknown> {
  const derived: Record<string, unknown> = {};
  for (const [key, child] of Object.entries(cascade)) {
    const path = prefix === '' ? key : `${prefix}.${key}`;
    if (isEditable(path)) {
      continue;
    }
    if (typeof child === 'object' && child !== null && !Array.isArray(child)) {
      const nested = dropEditable(child as Record<string, unknown>, path, isEditable);
      if (Object.keys(nested).length > 0) {
        derived[key] = nested;
      }
      continue;
    }
    derived[key] = child;
  }
  return derived;
}

export function createReviewStore(
  input: { readonly template: TemplateDetail; readonly values: Record<string, unknown> },
  deps: ReviewStoreDeps,
): ReviewStore {
  const clock = deps.now ?? Date.now;
  const schedule =
    deps.schedule ??
    ((callback: () => void, delayMs: number) => {
      const timer = setTimeout(callback, delayMs);
      return () => clearTimeout(timer);
    });
  const isEditable = editablePathMatcher(input.template.fields);
  const base = createSheetEditStore(
    { template: input.template, sheet: { id: '', data: input.values } },
    { client: deps.client, store: NO_DRAFTS, now: clock, schedule },
  );

  let lastRevision = base.getState().revision;
  let lastSentAt: number | undefined;
  let cancelTimer: (() => void) | undefined;
  let failed = false;
  let applying = false;
  const previewListeners = new Set<() => void>();

  const notifyPreview = () => {
    for (const listener of [...previewListeners]) {
      listener();
    }
  };

  const send = () => {
    cancelTimer = undefined;
    const snapshot = base.getState();
    const revision = snapshot.revision;
    lastSentAt = clock();
    deps.client
      .previewTemplate(input.template.id, reviewPayload(input.template.fields, snapshot.data))
      .then(
        (cascade) => {
          if (base.getState().revision !== revision) {
            return;
          }
          applying = true;
          try {
            base.applyReset(dropEditable(cascade, '', isEditable));
          } finally {
            applying = false;
          }
          lastRevision = base.getState().revision;
          failed = false;
          notifyPreview();
        },
        () => {
          if (base.getState().revision !== revision) {
            return;
          }
          failed = true;
          notifyPreview();
        },
      );
  };

  base.subscribe(() => {
    const current = base.getState().revision;
    if (applying || current === lastRevision) {
      return;
    }
    lastRevision = current;
    cancelTimer?.();
    cancelTimer = schedule(send, previewDelay(lastSentAt, clock()));
  });

  return {
    ...base,
    subscribePreview: (listener) => {
      previewListeners.add(listener);
      return () => {
        previewListeners.delete(listener);
      };
    },
    previewFailed: () => failed,
    dispose: () => {
      cancelTimer?.();
      cancelTimer = undefined;
    },
  };
}
