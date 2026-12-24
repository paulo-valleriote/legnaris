import { useEffect } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../app/providers';

export const ACCOUNT_QUERY_KEY = ['me', 'account'] as const;

export function useAccountUsername(enabled: boolean): string | null {
  const client = useApiClient();
  const queryClient = useQueryClient();

  const query = useQuery({
    queryKey: ACCOUNT_QUERY_KEY,
    queryFn: () => client.getCurrentAccount(),
    enabled,
    retry: false,
    refetchOnWindowFocus: false,
    staleTime: Infinity,
  });

  useEffect(() => {
    if (!enabled) {
      queryClient.removeQueries({ queryKey: ACCOUNT_QUERY_KEY });
    }
  }, [enabled, queryClient]);

  useEffect(
    () => () => {
      queryClient.removeQueries({ queryKey: ACCOUNT_QUERY_KEY });
    },
    [queryClient],
  );

  const username = enabled ? (query.data?.username.trim() ?? '') : '';
  return username === '' ? null : username;
}
