import type { ReactNode } from 'react';
import { describe, expect, it } from 'vitest';
import { act, renderHook, waitFor } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { AppProviders } from '../app/providers';
import { createApiClient } from '../api/client';
import type { Transport } from '../api/transport';
import type { TemplateSummary } from '../api/models/template';
import { useCatalog } from '../catalog/queries';
import { createDeferredTransport, successOutcome, withPlanUsage } from './fake_transport';

const BASE_URL = 'http://api.test';

const TWO_TEMPLATES: readonly TemplateSummary[] = [
  {
    id: 'dnd5e',
    name: 'Dungeons & Dragons 5e',
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
  {
    id: 'pbta',
    name: 'Powered by the Apocalypse',
    default: false,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
];

function clientWith(transport: Transport) {
  return createApiClient({ baseUrl: BASE_URL, transport: withPlanUsage(transport) });
}

function freshQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
}

describe('catalog query policy', () => {
  it('Edge: a second trigger while a request is in flight is joined, not duplicated', async () => {
    const deferred = createDeferredTransport();
    const client = clientWith(deferred.transport);
    const queryClient = freshQueryClient();
    const wrapper = ({ children }: { children: ReactNode }) => (
      <AppProviders client={client} queryClient={queryClient}>
        {children}
      </AppProviders>
    );

    const { result } = renderHook(() => useCatalog(), { wrapper });
    await waitFor(() => expect(result.current.isPending).toBe(true));
    expect(deferred.attempts).toBe(1);

    await act(async () => {
      void result.current.refetch();
      void result.current.refetch();
    });

    expect(deferred.attempts).toBe(1);

    deferred.resolve(successOutcome(TWO_TEMPLATES));
    await act(async () => {
      await Promise.resolve();
    });
  });
});
