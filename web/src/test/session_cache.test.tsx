import { act, render, waitFor } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { describe, expect, it } from 'vitest';
import type { AuthApi } from '../api/auth_api';
import { AppProviders, useApiClient, useAuthSession } from '../app/providers';
import type { ApiClient } from '../api/client';
import type { AuthSession } from '../auth/auth_session';
import { CAMPAIGNS_QUERY_KEY } from '../campaign/campaign_queries';
import { PLAN_QUERY_KEY, ownedSheetsKey } from '../catalog/queries';
import { createMemorySheetStore } from '../library/sheet_store';
import { createDeferredTransport, createFakeTransport, successOutcome } from './fake_transport';

const BASE_URL = 'http://api.test';
const ALICE_SHEETS = [
  { id: 'a1', templateId: 't', name: 'Alice', data: {}, createdAt: '', updatedAt: '' },
];
const BOB_SHEETS = [
  { id: 'b1', templateId: 't', name: 'Bob', data: {}, createdAt: '', updatedAt: '' },
];

function authApiWith(overrides: Partial<AuthApi> = {}): AuthApi {
  const unused = () => Promise.reject(new Error('not scripted'));
  return {
    register: unused,
    login: unused,
    refresh: () => Promise.resolve({ accessToken: 'alice-token' } as never),
    logout: () => Promise.resolve(),
    verifyChallenge: unused,
    resendChallenge: unused,
    forgotPassword: unused,
    resetPassword: unused,
    ...overrides,
  } as AuthApi;
}

function seedUserData(queryClient: QueryClient, sheets: unknown[]) {
  queryClient.setQueryData(ownedSheetsKey('character'), sheets);
  queryClient.setQueryData(CAMPAIGNS_QUERY_KEY, [{ id: 'c1', name: 'Keep' }]);
  queryClient.setQueryData(PLAN_QUERY_KEY, { sheets: {} });
}

function userDataKeys(queryClient: QueryClient): unknown[] {
  return [
    queryClient.getQueryData(ownedSheetsKey('character')),
    queryClient.getQueryData(CAMPAIGNS_QUERY_KEY),
    queryClient.getQueryData(PLAN_QUERY_KEY),
  ];
}

interface Harness {
  readonly queryClient: QueryClient;
  session(): AuthSession;
  client(): ApiClient;
}

function mountProviders(
  queryClient: QueryClient,
  transport: ReturnType<typeof createFakeTransport>['transport'],
  authApi: AuthApi,
): Harness {
  let captured: AuthSession | undefined;
  let capturedClient: ApiClient | undefined;
  function Probe() {
    const session = useAuthSession();
    const client = useApiClient();
    useEffect(() => {
      captured = session;
      capturedClient = client;
    }, [session, client]);
    return null;
  }
  render(
    <AppProviders
      apiBaseUrl={BASE_URL}
      transport={transport}
      authApi={authApi}
      queryClient={queryClient}
      sheetStore={createMemorySheetStore()}
      adsConfig={null}
    >
      <Probe />
    </AppProviders>,
  );
  return {
    queryClient,
    session() {
      if (captured === undefined) {
        throw new Error('the session is not mounted');
      }
      return captured;
    },
    client() {
      if (capturedClient === undefined) {
        throw new Error('the client is not mounted');
      }
      return capturedClient;
    },
  };
}

async function signedInHarness(sheets: unknown[] = ALICE_SHEETS) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const fake = createFakeTransport(successOutcome([]));
  const harness = mountProviders(queryClient, fake.transport, authApiWith());
  await act(async () => {
    await harness.session().restore();
  });
  seedUserData(queryClient, sheets);
  return harness;
}

describe('session boundary: per-user query cache', () => {
  it('Happy path: sign-out clears the sheets, campaigns and plan of the signed-out user', async () => {
    const harness = await signedInHarness();

    await act(async () => {
      await harness.session().logout();
    });

    expect(userDataKeys(harness.queryClient)).toEqual([undefined, undefined, undefined]);
  });

  it('Edge: an expired session (onUnauthorized) clears the same data', async () => {
    const harness = await signedInHarness();

    await act(async () => {
      await harness.session().onUnauthorized();
    });

    expect(userDataKeys(harness.queryClient)).toEqual([undefined, undefined, undefined]);
  });

  it('Edge: a request that was in flight at sign-out is rejected and never repopulates the cache', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const deferred = createDeferredTransport();
    const harness = mountProviders(queryClient, deferred.transport, authApiWith());
    await act(async () => {
      await harness.session().restore();
    });
    const key = ownedSheetsKey('character');
    const load = queryClient
      .fetchQuery({
        queryKey: key,
        queryFn: () => harness.client().listOwnedSheets('character'),
      })
      .then(
        () => 'resolved' as const,
        (error: unknown) => error,
      );

    await act(async () => {
      await harness.session().logout();
    });
    deferred.resolve(successOutcome(ALICE_SHEETS));

    const outcome = await load;
    expect(outcome).not.toBe('resolved');
    expect(outcome).toBeInstanceOf(Error);
    expect(queryClient.getQueryData(key)).toBeUndefined();
  });

  it('Edge: a second user signing in never sees the previous user data', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const fake = createFakeTransport(successOutcome(BOB_SHEETS));
    const harness = mountProviders(
      queryClient,
      fake.transport,
      authApiWith({
        login: () =>
          Promise.resolve({
            kind: 'session',
            session: { accessToken: 'bob-token' },
          } as never),
      }),
    );
    await act(async () => {
      await harness.session().restore();
    });
    seedUserData(queryClient, ALICE_SHEETS);

    await act(async () => {
      await harness
        .session()
        .login({ email: 'bob@example.test', password: 'secret-pass' } as never);
    });

    await waitFor(() => expect(harness.session().getSnapshot().state).toBe('authenticated'));
    expect(userDataKeys(queryClient)).toEqual([undefined, undefined, undefined]);
  });

  it('Error: a failed sign-out call still clears the cache', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const fake = createFakeTransport(successOutcome([]));
    const harness = mountProviders(
      queryClient,
      fake.transport,
      authApiWith({ logout: () => Promise.reject(new Error('offline')) }),
    );
    await act(async () => {
      await harness.session().restore();
    });
    seedUserData(queryClient, ALICE_SHEETS);

    await act(async () => {
      await harness.session().logout();
    });

    expect(userDataKeys(queryClient)).toEqual([undefined, undefined, undefined]);
  });
});
