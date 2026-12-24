import { describe, expect, it, vi } from 'vitest';
import type { ApiClient } from '../api/client';
import { parseTemplateDetail } from '../api/models/template';
import { createReviewStore, reviewPayload } from '../generate/review_store';
import { fieldTree, TEMPLATE_ID } from './sheet_fixtures';

function template() {
  return parseTemplateDetail({
    id: TEMPLATE_ID,
    name: 'Fantasy',
    default: true,
    kinds: ['character'],
    fields: fieldTree(),
  });
}

const VALUES = { identity: { characterName: 'Aragorn', level: 3 }, derived: { total: 4 } };

function deferredClient() {
  const pending: Array<{
    payload: Record<string, unknown>;
    resolve: (value: Record<string, unknown>) => void;
    reject: (error: Error) => void;
  }> = [];
  const previewTemplate = vi.fn(
    (_id: string, payload: Record<string, unknown>) =>
      new Promise<Record<string, unknown>>((resolve, reject) => {
        pending.push({ payload, resolve, reject });
      }),
  );
  return { client: { previewTemplate } as unknown as ApiClient, previewTemplate, pending };
}

const immediate = (callback: () => void) => {
  callback();
  return () => undefined;
};

describe('review payload', () => {
  it('Happy path: sends every editable leaf and never a derived leaf', () => {
    const payload = reviewPayload(template().fields, VALUES);

    expect(payload.identity).toEqual({ characterName: 'Aragorn', level: 3 });
    expect(payload).not.toHaveProperty('derived');
  });

  it('Edge: a missing value is left out instead of sent as undefined', () => {
    const payload = reviewPayload(template().fields, { identity: { level: 2 } });

    expect(payload.identity).toMatchObject({ level: 2 });
    expect(payload).not.toHaveProperty('derived');
  });
});

describe('review store recalculation', () => {
  it('Happy path: an edit previews every editable leaf and merges the cascade', async () => {
    const { client, previewTemplate, pending } = deferredClient();
    const store = createReviewStore(
      { template: template(), values: structuredClone(VALUES) },
      { client, schedule: immediate },
    );

    store.setPath('identity.level', 5);
    pending[0].resolve({ derived: { total: 6 } });
    await vi.waitFor(() => expect(store.getState().data).toMatchObject({ derived: { total: 6 } }));

    expect(previewTemplate).toHaveBeenCalledTimes(1);
    expect(pending[0].payload.identity).toEqual({ characterName: 'Aragorn', level: 5 });
    expect(store.getState().data).toMatchObject({ identity: { level: 5 } });
    expect(store.getState().editedPaths.has('identity.level')).toBe(true);
  });

  it('Edge: a late response is dropped when a newer edit arrived', async () => {
    const { client, pending } = deferredClient();
    const store = createReviewStore(
      { template: template(), values: structuredClone(VALUES) },
      { client, schedule: immediate },
    );

    store.setPath('identity.level', 5);
    store.setPath('identity.level', 7);
    pending[0].resolve({ derived: { total: 6 } });
    await Promise.resolve();
    await Promise.resolve();

    expect(store.getState().data).toMatchObject({ identity: { level: 7 }, derived: { total: 4 } });
    expect(store.previewFailed()).toBe(false);
  });

  it('Error: a failed preview keeps the edit and flags the failure', async () => {
    const { client, pending } = deferredClient();
    const store = createReviewStore(
      { template: template(), values: structuredClone(VALUES) },
      { client, schedule: immediate },
    );
    const notified = vi.fn();
    store.subscribePreview(notified);

    store.setPath('identity.level', 4);
    pending[0].reject(new Error('down'));
    await vi.waitFor(() => expect(store.previewFailed()).toBe(true));

    expect(store.getState().data).toMatchObject({ identity: { level: 4 } });
    expect(notified).toHaveBeenCalled();
  });

  it('Edge: reverting an edit to its original value is not an edit', () => {
    const { client } = deferredClient();
    const store = createReviewStore(
      { template: template(), values: structuredClone(VALUES) },
      { client, schedule: immediate },
    );

    store.setPath('identity.level', 9);
    store.setPath('identity.level', 3);

    expect(store.getState().editedPaths.size).toBe(0);
  });

  it('Edge: a recalculation that echoes an edited value does not make it the baseline', async () => {
    const { client, pending } = deferredClient();
    const store = createReviewStore(
      { template: template(), values: structuredClone(VALUES) },
      { client, schedule: immediate },
    );

    store.setPath('identity.level', 5);
    pending[0].resolve({ identity: { level: 5 }, derived: { total: 6 } });
    await vi.waitFor(() => expect(store.getState().data).toMatchObject({ derived: { total: 6 } }));
    store.setPath('identity.level', 3);

    expect(store.getState().editedPaths.size).toBe(0);
  });

  it('Edge: after a recalculation an edit still counts as an edit', async () => {
    const { client, pending } = deferredClient();
    const store = createReviewStore(
      { template: template(), values: structuredClone(VALUES) },
      { client, schedule: immediate },
    );

    store.setPath('identity.level', 5);
    pending[0].resolve({ derived: { total: 6 } });
    await vi.waitFor(() => expect(store.getState().data).toMatchObject({ derived: { total: 6 } }));

    expect(store.getState().editedPaths.has('identity.level')).toBe(true);
  });
});
