import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../app/providers';

export function sheetCampaignsKey(sheetId: string) {
  return ['sheet', sheetId, 'campaigns'] as const;
}

export function useSheetCampaigns(sheetId: string | undefined) {
  const client = useApiClient();

  return useQuery({
    queryKey: sheetCampaignsKey(sheetId ?? ''),
    queryFn: () => client.listSheetCampaigns(sheetId as string),
    enabled: sheetId !== undefined,
    retry: false,
    refetchOnWindowFocus: false,
  });
}
