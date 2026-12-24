import { useQueries } from '@tanstack/react-query';
import { useCampaigns } from '../campaign/campaign_queries';
import { ownedSheetsKey } from '../catalog/queries';
import { CAMPAIGNS_PATH, SHEETS_PATH } from '../app/routes';
import { useApiClient } from '../app/providers';
import { SHEET_KINDS } from '../api/models/plan';
import type { SheetKind } from '../api/models/plan';
import type { OwnedSheet } from '../api/models/sheet';
import type {
  Campaign,
  CampaignMember,
  CampaignSheet,
  CampaignSummary,
  NpcLink,
} from '../api/models/campaign';
import { useCampaignSheets, useNpcLinks } from '../campaign/campaign_queries';
import { message } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';
import type { SwitcherGroup, SwitcherRow } from '../ui/switcher_rows';
import type { SwitcherStatus } from '../ui/switcher_panel';

export interface SiblingSource {
  readonly groups: readonly SwitcherGroup[];
  readonly status: SwitcherStatus;
  readonly partial: boolean;
  readonly known: boolean;
  readonly otherCount: number;
  readonly retry: () => void;
}

const SHEET_GROUP_TITLES: Readonly<Record<SheetKind, MessageKey>> = {
  character: 'sheet.ownCharacters',
  npc: 'sheet.ownNpcs',
  enemy: 'sheet.ownEnemies',
};

function trimmedOrUndefined(value: string | undefined): string | undefined {
  const trimmed = value?.trim() ?? '';
  return trimmed === '' ? undefined : trimmed;
}

export function sheetRow(sheet: OwnedSheet, currentId: string): SwitcherRow {
  const detail = trimmedOrUndefined(sheet.summary);
  return {
    id: sheet.id,
    label: sheet.name,
    ...(detail === undefined ? {} : { detail }),
    href: `${SHEETS_PATH}/${encodeURIComponent(sheet.id)}`,
    current: sheet.id === currentId,
  };
}

export function campaignRow(campaign: CampaignSummary, currentId: string): SwitcherRow {
  return {
    id: campaign.id,
    label: campaign.name,
    detail:
      campaign.viewerRole === 'gm' ? message('campaigns.roleGm') : message('campaigns.rolePlayer'),
    href: `${CAMPAIGNS_PATH}/${encodeURIComponent(campaign.id)}`,
    current: campaign.id === currentId,
  };
}

export function campaignPlayerRow(
  sheet: CampaignSheet,
  campaign: Campaign,
  currentId: string,
): SwitcherRow {
  const owner = campaign.members.find((member: CampaignMember) => member.userId === sheet.ownerId);
  const detail = trimmedOrUndefined(owner?.username);
  return {
    id: `player:${sheet.id}`,
    label: sheet.name,
    ...(detail === undefined ? {} : { detail }),
    href: `${CAMPAIGNS_PATH}/${encodeURIComponent(campaign.id)}/sheets/${encodeURIComponent(sheet.id)}`,
    current: sheet.id === currentId,
  };
}

export function campaignNpcRow(link: NpcLink, campaign: Campaign, currentId: string): SwitcherRow {
  return {
    id: `npc:${link.sheetId}`,
    label: link.name,
    href: `${CAMPAIGNS_PATH}/${encodeURIComponent(campaign.id)}/npcs/${encodeURIComponent(link.sheetId)}`,
    current: link.sheetId === currentId,
  };
}

function countOthers(groups: readonly SwitcherGroup[]): number {
  return groups.reduce(
    (total, group) => total + group.rows.filter((row) => !row.current).length,
    0,
  );
}

export function useOwnSheetSiblings(open: boolean, currentId: string): SiblingSource {
  const client = useApiClient();
  const results = useQueries({
    queries: SHEET_KINDS.map((kind) => ({
      queryKey: ownedSheetsKey(kind),
      queryFn: () => client.listOwnedSheets(kind),
      enabled: open,
      retry: false,
    })),
  });

  const groups: SwitcherGroup[] = [];
  SHEET_KINDS.forEach((kind, index) => {
    const sheets = results[index]?.data;
    if (sheets === undefined || sheets.length === 0) {
      return;
    }
    groups.push({
      id: kind,
      title: message(SHEET_GROUP_TITLES[kind]),
      rows: sheets.map((sheet) => sheetRow(sheet, currentId)),
    });
  });

  const state = sourceState(results);
  return {
    groups,
    status: state.status,
    partial: state.partial,
    known: state.known,
    otherCount: countOthers(groups),
    retry: () => {
      for (const result of results) {
        if (result.isError) {
          void result.refetch();
        }
      }
    },
  };
}

export function useCampaignSiblings(open: boolean, currentId: string): SiblingSource {
  const query = useCampaigns(open);
  const campaigns = query.data;
  const groups: SwitcherGroup[] =
    campaigns === undefined || campaigns.length === 0
      ? []
      : [
          {
            id: 'campaigns',
            title: message('nav.campaigns'),
            rows: campaigns.map((campaign) => campaignRow(campaign, currentId)),
          },
        ];

  const status: SwitcherStatus =
    campaigns === undefined ? (query.isError ? 'failed' : 'loading') : 'ready';

  return {
    groups,
    status,
    partial: campaigns !== undefined && query.isError,
    known: campaigns !== undefined,
    otherCount: countOthers(groups),
    retry: () => {
      void query.refetch();
    },
  };
}

interface QueryLike {
  readonly data: unknown;
  readonly isError: boolean;
}

function sourceState(results: readonly QueryLike[]) {
  const loading = results.some((result) => result.data === undefined && !result.isError);
  const failed = results.filter((result) => result.data === undefined && result.isError).length;
  const status: SwitcherStatus = loading
    ? 'loading'
    : failed === results.length
      ? 'failed'
      : 'ready';
  return {
    status,
    partial: status === 'ready' && failed > 0,
    known: results.every((result) => result.data !== undefined),
  };
}

export function useCampaignSheetSiblings(
  open: boolean,
  campaign: Campaign,
  currentId: string,
): SiblingSource {
  const players = useCampaignSheets(campaign.id, open);
  const npcs = useNpcLinks(campaign.id, open);
  const groups: SwitcherGroup[] = [];
  if (players.data !== undefined && players.data.length > 0) {
    groups.push({
      id: 'players',
      title: message('campaign.playersHeading'),
      rows: players.data.map((sheet) => campaignPlayerRow(sheet, campaign, currentId)),
    });
  }
  if (npcs.data !== undefined && npcs.data.length > 0) {
    groups.push({
      id: 'npcs',
      title: message('campaign.npcsHeading'),
      rows: npcs.data.map((link) => campaignNpcRow(link, campaign, currentId)),
    });
  }
  const state = sourceState([players, npcs]);
  return {
    groups,
    status: state.status,
    partial: state.partial,
    known: state.known,
    otherCount: countOthers(groups),
    retry: () => {
      for (const result of [players, npcs]) {
        if (result.isError) {
          void result.refetch();
        }
      }
    },
  };
}
