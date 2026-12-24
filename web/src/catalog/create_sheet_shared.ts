import type { QueryClient } from '@tanstack/react-query';
import type { ApiClient } from '../api/client';
import { failureCopy } from '../api/error_mapper';
import type { Sheet } from '../api/models/sheet';
import type { SheetKind } from '../api/models/plan';
import type { MessageKey } from '../l10n/strings';
import { PLAN_QUERY_KEY, seedCreatedSheet } from './queries';

export const KIND_LABEL_KEYS = {
  character: 'catalog.kindCharacter',
  npc: 'kind.npc',
  enemy: 'kind.enemy',
} as const satisfies Record<SheetKind, MessageKey>;

export const OWNED_SHEETS_QUERY_KEY = ['ownedSheets'] as const;

export function describeFailure(error: unknown): string {
  return failureCopy(error);
}

export interface NewSheetRequest {
  readonly client: ApiClient;
  readonly queryClient: QueryClient;
  readonly templateId: string;
  readonly kind: SheetKind;
  readonly sheetName: string;
  readonly campaignId?: string;
}

export async function createSheetAndSeed({
  client,
  queryClient,
  templateId,
  kind,
  sheetName,
  campaignId,
}: NewSheetRequest): Promise<Sheet> {
  try {
    const sheet = await client.createSheet({
      templateId,
      kind,
      sheetName,
      ...(campaignId === undefined ? {} : { campaignId }),
    });
    seedCreatedSheet(queryClient, sheet);
    void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
    void queryClient.invalidateQueries({ queryKey: OWNED_SHEETS_QUERY_KEY });
    return sheet;
  } catch (error: unknown) {
    void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
    throw error;
  }
}
