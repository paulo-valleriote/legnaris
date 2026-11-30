import { useQuery } from '@tanstack/react-query';
import type { LicenseSection } from '../api/models/license';
import { useApiClient } from '../app/providers';

export const LICENSES_QUERY_KEY = ['licenses'] as const;

/** The legal notices the license texts come from; the client never holds a copy of them. */
export function useLicenses() {
  const client = useApiClient();

  return useQuery<LicenseSection[]>({
    queryKey: LICENSES_QUERY_KEY,
    queryFn: () => client.listLicenses(),
    staleTime: 5 * 60 * 1000,
    retry: false,
    refetchOnWindowFocus: false,
  });
}
