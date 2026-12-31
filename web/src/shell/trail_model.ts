import { matchPath } from 'react-router-dom';
import {
  CAMPAIGN_DETAIL_PATH,
  CAMPAIGN_NPC_PATH,
  CAMPAIGN_SHEET_PATH,
  CAMPAIGNS_PATH,
  FEEDBACK_PATH,
  JOIN_PATH,
  PLANS_PATH,
  SHEETS_PATH,
} from '../app/routes';
import { ACCOUNT_PATH } from './nav_paths';

export type TrailEntityKind = 'sheet' | 'campaign';

export interface TrailEntity {
  readonly kind: TrailEntityKind;
  readonly id: string;
}

export interface TrailLevel {
  readonly label: string;
  readonly to?: string;
  readonly entity?: TrailEntity;
  readonly live?: true;
}

export type TrailShape =
  | { readonly kind: 'roots' }
  | { readonly kind: 'path'; readonly levels: readonly TrailLevel[] }
  | { readonly kind: 'single'; readonly level: TrailLevel };

export interface LiveName {
  readonly id: string;
  readonly name: string;
}

export interface TrailNames {
  readonly sheet?: LiveName;
  readonly campaign?: LiveName;
  readonly generate?: LiveName;
}

export interface TrailLabels {
  readonly sheets: string;
  readonly campaigns: string;
  readonly sheet: string;
  readonly campaign: string;
  readonly npc: string;
  readonly generate: string;
  readonly account: string;
  readonly plans: string;
  readonly feedback: string;
  readonly join: string;
  readonly notFound: string;
}

function liveLevel(
  live: LiveName | undefined,
  id: string | undefined,
  fallback: string,
): { readonly label: string; readonly live?: true } {
  if (live === undefined || id === undefined || live.id !== id) {
    return { label: fallback };
  }
  const trimmed = live.name.trim();
  return trimmed === '' ? { label: fallback } : { label: trimmed, live: true };
}

function paramOf(pathname: string, pattern: string, param: string): string | undefined {
  const match = matchPath(pattern, pathname);
  return match?.params[param];
}

const SHEET_PATTERN = '/sheets/:id';
const GENERATE_PATTERN = '/generate/:templateId';

export function trailFor(pathname: string, names: TrailNames, labels: TrailLabels): TrailShape {
  if (matchPath(SHEETS_PATH, pathname) !== null) {
    return { kind: 'roots' };
  }
  if (matchPath(CAMPAIGNS_PATH, pathname) !== null) {
    return { kind: 'roots' };
  }

  const sheetsLevel: TrailLevel = { label: labels.sheets, to: SHEETS_PATH };
  const campaignsLevel: TrailLevel = { label: labels.campaigns, to: CAMPAIGNS_PATH };

  const sheetId = paramOf(pathname, SHEET_PATTERN, 'id');
  if (sheetId !== undefined) {
    const named = liveLevel(names.sheet, sheetId, labels.sheet);
    return {
      kind: 'path',
      levels: [sheetsLevel, { ...named, entity: { kind: 'sheet', id: sheetId } }],
    };
  }

  const templateId = paramOf(pathname, GENERATE_PATTERN, 'templateId');
  if (templateId !== undefined) {
    const named = liveLevel(names.generate, templateId, labels.generate);
    return { kind: 'path', levels: [sheetsLevel, named] };
  }

  const campaignId = paramOf(pathname, CAMPAIGN_DETAIL_PATH, 'id');
  if (campaignId !== undefined) {
    const named = liveLevel(names.campaign, campaignId, labels.campaign);
    return {
      kind: 'path',
      levels: [campaignsLevel, { ...named, entity: { kind: 'campaign', id: campaignId } }],
    };
  }

  const npc = matchPath(CAMPAIGN_NPC_PATH, pathname);
  const nested = npc ?? matchPath(CAMPAIGN_SHEET_PATH, pathname);
  if (nested !== null) {
    const parentId = nested.params.id ?? '';
    const childId = nested.params.sheetId ?? '';
    const isNpc = npc !== null;
    const parent = liveLevel(names.campaign, parentId, labels.campaign);
    const child = liveLevel(names.sheet, childId, isNpc ? labels.npc : labels.sheet);
    return {
      kind: 'path',
      levels: [
        campaignsLevel,
        {
          ...parent,
          to: `${CAMPAIGNS_PATH}/${encodeURIComponent(parentId)}`,
          entity: { kind: 'campaign', id: parentId },
        },
        { ...child, entity: { kind: 'sheet', id: childId } },
      ],
    };
  }

  if (matchPath(ACCOUNT_PATH, pathname) !== null) {
    return { kind: 'single', level: { label: labels.account } };
  }
  if (matchPath(PLANS_PATH, pathname) !== null) {
    return { kind: 'single', level: { label: labels.plans } };
  }
  if (matchPath(FEEDBACK_PATH, pathname) !== null) {
    return { kind: 'single', level: { label: labels.feedback } };
  }
  if (matchPath(JOIN_PATH, pathname) !== null) {
    return { kind: 'single', level: { label: labels.join } };
  }
  return { kind: 'single', level: { label: labels.notFound } };
}

export function switchableEntity(
  levels: readonly TrailLevel[],
  index: number,
): TrailEntity | undefined {
  const entity = levels[index]?.entity;
  if (entity === undefined) {
    return undefined;
  }
  if (entity.kind === 'campaign') {
    return entity;
  }
  if (levels.length === 2 && index === 1) {
    return entity;
  }
  return levels.length === 3 && index === 2 && levels[1]?.entity?.kind === 'campaign'
    ? entity
    : undefined;
}

export function campaignOfSheet(levels: readonly TrailLevel[], index: number): string | undefined {
  const parent = levels[1]?.entity;
  return levels.length === 3 && index === 2 && parent?.kind === 'campaign' ? parent.id : undefined;
}
