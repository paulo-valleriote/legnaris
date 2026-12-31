import type {
  Campaign,
  CampaignInvite,
  CampaignSheet,
  CampaignSheetResult,
  CampaignSummary,
  NpcLink,
} from './models/campaign';
import {
  parseCampaign,
  parseCampaignInvite,
  parseCampaignSheets,
  parseJoinedCampaign,
  parseCampaignSummaries,
  parseNpcLink,
  parseNpcLinks,
} from './models/campaign';
import type { AcceptedGeneration, Generation } from './models/generation';
import {
  parseAcceptedGeneration,
  parseCreatedGenerationId,
  parseGeneration,
} from './models/generation';
import type { ChatPage, RealtimeTicket } from './models/chat';
import { parseChatPage, parseRealtimeTicket } from './models/chat';
import { BILLING_PATHS, parseRedirectUrl } from './models/billing';
import type { StepUpAction, StepUpChallenge, StepUpGrant } from './models/step_up';
import {
  parseStepUpChallenge,
  parseStepUpGrant,
  STEP_UP_HEADER,
  STEP_UP_PATHS,
} from './models/step_up';

import type { DiceBlock } from './models/dice';
import { diceBlockToWire } from './models/dice';
import type { Layout } from './models/layout';
import { layoutToWire, parseLayoutResponse } from './models/layout';
import type { AccountProfile } from './models/account';
import { parseAccountProfile } from './models/account';
import type { PlanUsage, SheetKind } from './models/plan';
import { parsePlanUsage } from './models/plan';
import { exportFileNameFromDisposition } from './models/sheet_export';
import type { OwnedSheet, Sheet } from './models/sheet';
import { parseOwnedSheetList, parseSheet } from './models/sheet';
import type { SheetCampaign } from './models/sheet_campaign';
import { parseSheetCampaigns } from './models/sheet_campaign';
import type { LicenseSection } from './models/license';
import { parseLicenseSections } from './models/license';
import type { TemplateDetail, TemplateSummary } from './models/template';
import { parseTemplateCatalog, parseTemplateDetail } from './models/template';
import { drift, hasEntries, isPlainObject } from './parse';
import type { CallerOptions } from './request';
import type { RequestCaller } from './request';
import { createCaller, DEFAULT_REQUEST_TIMEOUT_MS, DEFAULT_RETRY_DELAY_MS } from './request';

export { DEFAULT_REQUEST_TIMEOUT_MS, DEFAULT_RETRY_DELAY_MS };

export interface HealthPayload {
  readonly status: string;
}

export interface CreateSheetInput {
  readonly templateId: string;
  readonly kind: SheetKind;
  readonly sheetName: string;
  readonly campaignId?: string;
}

export interface FeedbackInput {
  readonly category: 'bug' | 'idea' | 'question';
  readonly message: string;
  readonly page: string;
  readonly appVersion: string;
}

export interface JoinCampaignInput {
  readonly code: string;
  readonly password?: string | undefined;
  readonly sheetId?: string | undefined;
}

export interface VerifyStepUpInput {
  readonly challengeId: string;
  readonly code: string;
}

export type ApiClientOptions = CallerOptions;

export interface ApiClient {
  health(): Promise<HealthPayload>;
  listTemplates(): Promise<TemplateSummary[]>;
  listLicenses(): Promise<LicenseSection[]>;
  getTemplate(id: string): Promise<TemplateDetail>;
  createSheet(input: CreateSheetInput): Promise<Sheet>;
  importSheet(body: string): Promise<Sheet>;
  getMyPlan(): Promise<PlanUsage>;
  getCurrentAccount(): Promise<AccountProfile>;
  createCheckout(): Promise<string>;
  openPortal(): Promise<string>;
  requestRefund(stepUpToken?: string): Promise<void>;
  requestStepUp(action: StepUpAction): Promise<StepUpChallenge>;
  verifyStepUp(input: VerifyStepUpInput): Promise<StepUpGrant>;
  getSheet(id: string): Promise<Sheet>;
  getMySheet(): Promise<Sheet>;
  exportSheet(
    id: string,
  ): Promise<{ readonly body: string; readonly fileName: string | undefined }>;
  deleteSheet(id: string): Promise<void>;
  duplicateSheet(id: string): Promise<Sheet>;
  patchSheet(
    id: string,
    changeSet: Record<string, unknown>,
    dice?: DiceBlock,
  ): Promise<Record<string, unknown>>;
  previewSheet(id: string, changeSet: Record<string, unknown>): Promise<Record<string, unknown>>;
  resetSheet(id: string, actionId: string, requestId: string): Promise<Record<string, unknown>>;
  listSheetCampaigns(id: string): Promise<SheetCampaign[]>;
  setLayout(id: string, layout: Layout | null): Promise<Layout | null>;
  revokeLlmConsent(): Promise<void>;
  grantLlmConsent(version: string): Promise<void>;
  sendFeedback(input: FeedbackInput): Promise<void>;
  createGeneration(input: CreateGenerationInput): Promise<string>;
  getGeneration(id: string): Promise<Generation>;
  acceptGeneration(id: string, input: AcceptGenerationInput): Promise<AcceptedGeneration>;
  discardGeneration(id: string): Promise<void>;
  previewTemplate(
    templateId: string,
    changeSet: Record<string, unknown>,
  ): Promise<Record<string, unknown>>;
  listCampaigns(): Promise<CampaignSummary[]>;
  createCampaign(input: CreateCampaignInput): Promise<Campaign>;
  getCampaign(id: string): Promise<Campaign>;
  leaveCampaign(id: string): Promise<void>;
  deleteCampaign(id: string): Promise<void>;
  changeMemberRole(campaignId: string, userId: string, action: MemberAction): Promise<Campaign>;
  removeMember(campaignId: string, userId: string): Promise<Campaign>;
  linkCharacter(campaignId: string, sheetId: string): Promise<Campaign>;
  unlinkCharacter(campaignId: string): Promise<Campaign>;
  listCampaignSheets(campaignId: string): Promise<CampaignSheet[]>;
  getCampaignSheet(
    campaignId: string,
    sheetId: string,
    etag: string | undefined,
  ): Promise<CampaignSheetResult>;
  linkNpc(campaignId: string, sheetId: string): Promise<NpcLink>;
  unlinkNpc(campaignId: string, sheetId: string): Promise<void>;
  revealNpc(campaignId: string, sheetId: string): Promise<NpcLink>;
  hideNpc(campaignId: string, sheetId: string): Promise<NpcLink>;
  listNpcLinks(campaignId: string): Promise<NpcLink[]>;
  getCampaignNpc(
    campaignId: string,
    sheetId: string,
    etag: string | undefined,
  ): Promise<CampaignSheetResult>;
  joinCampaign(input: JoinCampaignInput): Promise<Campaign>;
  getCampaignInvite(code: string): Promise<CampaignInvite>;
  previewCampaignInvite(code: string, password: string): Promise<CampaignInvite>;
  rotateInvite(campaignId: string): Promise<Campaign>;
  setCampaignPassword(campaignId: string, password: string): Promise<Campaign>;
  clearCampaignPassword(campaignId: string): Promise<Campaign>;
  listOwnedSheets(kind: SheetKind): Promise<OwnedSheet[]>;
  createRealtimeTicket(): Promise<RealtimeTicket>;
  listChatMessages(campaignId: string, before?: string): Promise<ChatPage>;
}

export type CreateCampaignInput =
  | { readonly name: string; readonly gameSystem: string }
  | { readonly name: string; readonly templateId: string };

export type MemberAction = 'promote' | 'demote';

export type GenerationThreat = 'civilian' | 'standard' | 'strong' | 'legendary';

export interface CreateGenerationInput {
  readonly templateId: string;
  readonly kind: SheetKind;
  readonly concept: string;
  readonly partyLevel?: number;
  readonly threat?: GenerationThreat;
}

export interface AcceptGenerationInput {
  readonly sheetName: string;
  readonly values: Record<string, unknown>;
}

function decodeHealth(data: unknown): HealthPayload {
  if (!isPlainObject(data) || typeof data['status'] !== 'string') {
    throw drift('health payload is missing a string status');
  }

  return { status: data['status'] };
}

function saveBody(changeSet: Record<string, unknown>, dice: DiceBlock | undefined): object {
  if (dice === undefined) {
    return { data: changeSet };
  }
  return hasEntries(changeSet)
    ? { data: changeSet, ...diceBlockToWire(dice) }
    : diceBlockToWire(dice);
}

function joinBody(input: JoinCampaignInput): {
  code: string;
  password?: string;
  sheet_id?: string;
} {
  return {
    code: input.code,
    ...(input.password === undefined ? {} : { password: input.password }),
    ...(input.sheetId === undefined ? {} : { sheet_id: input.sheetId }),
  };
}

function createCampaignBody(input: CreateCampaignInput): object {
  return 'gameSystem' in input
    ? { name: input.name, game_system: input.gameSystem }
    : { name: input.name, template_id: input.templateId };
}

function decodeChangeSet(data: unknown): Record<string, unknown> {
  if (!isPlainObject(data)) {
    throw drift('sheet update payload is not an object');
  }

  return data;
}

export function createApiClient(options: ApiClientOptions): ApiClient {
  const caller = createCaller(options);

  return {
    health: () => caller.call('GET', '/health', undefined, decodeHealth),
    listTemplates: () => caller.call('GET', '/templates', undefined, parseTemplateCatalog),
    listLicenses: () => caller.call('GET', '/licenses', undefined, parseLicenseSections),
    getTemplate: (id) =>
      caller.call('GET', `/templates/${encodeURIComponent(id)}`, undefined, parseTemplateDetail),
    createSheet: (input) =>
      caller.call(
        'POST',
        '/sheets',
        JSON.stringify({
          template_id: input.templateId,
          kind: input.kind,
          sheet_name: input.sheetName,
          ...(input.campaignId === undefined ? {} : { campaign_id: input.campaignId }),
        }),
        parseSheet,
      ),
    importSheet: (body) => caller.call('POST', '/sheets/import', body, parseSheet),
    getMyPlan: () => caller.call('GET', '/me/plan', undefined, parsePlanUsage),
    getCurrentAccount: () => caller.call('GET', '/auth/me', undefined, parseAccountProfile),
    createCheckout: () => caller.call('POST', BILLING_PATHS.checkout, undefined, parseRedirectUrl),
    openPortal: () => caller.call('POST', BILLING_PATHS.portal, undefined, parseRedirectUrl),
    requestRefund: (stepUpToken) =>
      caller.callNoContent(
        'POST',
        BILLING_PATHS.refund,
        undefined,
        stepUpToken === undefined ? undefined : { headers: { [STEP_UP_HEADER]: stepUpToken } },
      ),
    requestStepUp: (action) =>
      caller.call('POST', STEP_UP_PATHS.issue, JSON.stringify({ action }), parseStepUpChallenge),
    verifyStepUp: (input) =>
      caller.call(
        'POST',
        STEP_UP_PATHS.verify,
        JSON.stringify({ challenge_id: input.challengeId, code: input.code }),
        parseStepUpGrant,
      ),
    getSheet: (id) =>
      caller.call('GET', `/sheets/${encodeURIComponent(id)}`, undefined, parseSheet),
    exportSheet: async (id) => {
      const raw = await caller.callRaw('GET', `/sheets/${encodeURIComponent(id)}/export`);
      return {
        body: raw.body,
        fileName: exportFileNameFromDisposition(raw.contentDisposition),
      };
    },
    getMySheet: () => caller.call('GET', '/sheets', undefined, parseSheet),
    deleteSheet: (id) =>
      caller.callNoContent('DELETE', `/sheets/${encodeURIComponent(id)}`, undefined),
    duplicateSheet: (id) =>
      caller.call('POST', `/sheets/${encodeURIComponent(id)}/duplicate`, undefined, parseSheet),
    patchSheet: (id, changeSet, dice) =>
      caller.call(
        'PATCH',
        `/sheets/${encodeURIComponent(id)}`,
        JSON.stringify(saveBody(changeSet, dice)),
        decodeChangeSet,
      ),
    previewSheet: (id, changeSet) =>
      caller.call(
        'POST',
        `/sheets/${encodeURIComponent(id)}/preview`,
        JSON.stringify({ data: changeSet }),
        decodeChangeSet,
      ),
    resetSheet: (id, actionId, requestId) =>
      caller.call(
        'POST',
        `/sheets/${encodeURIComponent(id)}/resets/${encodeURIComponent(actionId)}`,
        JSON.stringify({ request_id: requestId }),
        decodeChangeSet,
      ),
    listSheetCampaigns: (id) =>
      caller.call(
        'GET',
        `/sheets/${encodeURIComponent(id)}/campaigns`,
        undefined,
        parseSheetCampaigns,
      ),
    setLayout: (id, layout) =>
      caller.call(
        'PUT',
        `/sheets/${encodeURIComponent(id)}/layout`,
        JSON.stringify({ layout: layout === null ? null : layoutToWire(layout) }),
        parseLayoutResponse,
      ),
    revokeLlmConsent: () => caller.callNoContent('DELETE', '/me/llm-consent', undefined),
    grantLlmConsent: (version) =>
      caller.callNoContent('PUT', '/me/llm-consent', JSON.stringify({ version })),
    sendFeedback: (input) =>
      caller.callNoContent(
        'POST',
        '/feedback',
        JSON.stringify({
          category: input.category,
          message: input.message,
          page: input.page,
          app_version: input.appVersion,
        }),
      ),
    createGeneration: (input) =>
      caller.call(
        'POST',
        '/generations',
        JSON.stringify({
          template_id: input.templateId,
          kind: input.kind,
          concept: input.concept,
          ...(input.partyLevel === undefined ? {} : { partyLevel: input.partyLevel }),
          ...(input.threat === undefined ? {} : { threat: input.threat }),
        }),
        parseCreatedGenerationId,
      ),
    getGeneration: (id) =>
      caller.call('GET', `/generations/${encodeURIComponent(id)}`, undefined, parseGeneration),
    acceptGeneration: (id, input) =>
      caller.call(
        'POST',
        `/generations/${encodeURIComponent(id)}/accept`,
        JSON.stringify({ sheet_name: input.sheetName, values: input.values }),
        parseAcceptedGeneration,
      ),
    discardGeneration: (id) =>
      caller.callNoContent('DELETE', `/generations/${encodeURIComponent(id)}`, undefined),
    previewTemplate: (templateId, changeSet) =>
      caller.call(
        'POST',
        `/templates/${encodeURIComponent(templateId)}/preview`,
        JSON.stringify({ data: changeSet }),
        decodeChangeSet,
      ),
    listCampaigns: () => caller.call('GET', '/campaigns', undefined, parseCampaignSummaries),
    createCampaign: (input) =>
      caller.call('POST', '/campaigns', JSON.stringify(createCampaignBody(input)), parseCampaign),
    getCampaign: (id) =>
      caller.call('GET', `/campaigns/${encodeURIComponent(id)}`, undefined, parseCampaign),
    leaveCampaign: (id) =>
      caller.callNoContent('POST', `/campaigns/${encodeURIComponent(id)}/leave`, undefined),
    deleteCampaign: (id) =>
      caller.callNoContent('DELETE', `/campaigns/${encodeURIComponent(id)}`, undefined),
    changeMemberRole: (campaignId, userId, action) =>
      caller.call('POST', memberPath(campaignId, userId, action), undefined, parseCampaign),
    removeMember: (campaignId, userId) =>
      caller.call('POST', memberPath(campaignId, userId, 'remove'), undefined, parseCampaign),
    linkCharacter: (campaignId, sheetId) =>
      caller.call(
        'PUT',
        `/campaigns/${encodeURIComponent(campaignId)}/character`,
        JSON.stringify({ sheet_id: sheetId }),
        parseCampaign,
      ),
    unlinkCharacter: (campaignId) =>
      caller.call(
        'DELETE',
        `/campaigns/${encodeURIComponent(campaignId)}/character`,
        undefined,
        parseCampaign,
      ),
    listCampaignSheets: (campaignId) =>
      caller.call(
        'GET',
        `/campaigns/${encodeURIComponent(campaignId)}/sheets`,
        undefined,
        parseCampaignSheets,
      ),
    getCampaignSheet: (campaignId, sheetId, etag) =>
      readCampaignSheet(caller, campaignSheetPath(campaignId, 'sheets', sheetId), etag),
    linkNpc: (campaignId, sheetId) =>
      caller.call(
        'PUT',
        `/campaigns/${encodeURIComponent(campaignId)}/npcs`,
        JSON.stringify({ sheet_id: sheetId }),
        parseNpcLink,
      ),
    unlinkNpc: (campaignId, sheetId) =>
      caller.callNoContent(
        'DELETE',
        `/campaigns/${encodeURIComponent(campaignId)}/npcs/${encodeURIComponent(sheetId)}`,
        undefined,
      ),
    revealNpc: (campaignId, sheetId) =>
      caller.call(
        'PUT',
        `/campaigns/${encodeURIComponent(campaignId)}/npcs/${encodeURIComponent(sheetId)}/reveal`,
        undefined,
        parseNpcLink,
      ),
    hideNpc: (campaignId, sheetId) =>
      caller.call(
        'DELETE',
        `/campaigns/${encodeURIComponent(campaignId)}/npcs/${encodeURIComponent(sheetId)}/reveal`,
        undefined,
        parseNpcLink,
      ),
    listNpcLinks: (campaignId) =>
      caller.call(
        'GET',
        `/campaigns/${encodeURIComponent(campaignId)}/npcs`,
        undefined,
        parseNpcLinks,
      ),
    getCampaignNpc: (campaignId, sheetId, etag) =>
      readCampaignSheet(caller, campaignSheetPath(campaignId, 'npcs', sheetId), etag),
    rotateInvite: (campaignId) =>
      caller.call(
        'POST',
        `/campaigns/${encodeURIComponent(campaignId)}/invite/rotate`,
        undefined,
        parseCampaign,
      ),
    setCampaignPassword: (campaignId, password) =>
      caller.call(
        'PUT',
        `/campaigns/${encodeURIComponent(campaignId)}/password`,
        JSON.stringify({ password }),
        parseCampaign,
      ),
    clearCampaignPassword: (campaignId) =>
      caller.call(
        'DELETE',
        `/campaigns/${encodeURIComponent(campaignId)}/password`,
        undefined,
        parseCampaign,
      ),
    listOwnedSheets: (kind) =>
      caller.call(
        'GET',
        `/sheets/owned?kind=${encodeURIComponent(kind)}`,
        undefined,
        parseOwnedSheetList,
      ),
    joinCampaign: (input) =>
      caller.call('POST', '/campaigns/join', JSON.stringify(joinBody(input)), parseJoinedCampaign),
    getCampaignInvite: (code) =>
      caller.call(
        'GET',
        `/campaigns/invite/${encodeURIComponent(code)}`,
        undefined,
        parseCampaignInvite,
      ),
    previewCampaignInvite: (code, password) =>
      caller.call(
        'POST',
        `/campaigns/invite/${encodeURIComponent(code)}/preview`,
        JSON.stringify({ password }),
        parseCampaignInvite,
      ),
    createRealtimeTicket: () =>
      caller.call('POST', '/realtime/ticket', undefined, parseRealtimeTicket),
    listChatMessages: (campaignId, before) =>
      caller.call(
        'GET',
        `/campaigns/${encodeURIComponent(campaignId)}/chat/messages${
          before === undefined ? '' : `?before=${encodeURIComponent(before)}`
        }`,
        undefined,
        parseChatPage,
      ),
  };
}

function campaignSheetPath(
  campaignId: string,
  segment: 'sheets' | 'npcs',
  sheetId: string,
): string {
  return `/campaigns/${encodeURIComponent(campaignId)}/${segment}/${encodeURIComponent(sheetId)}`;
}

async function readCampaignSheet(
  caller: RequestCaller,
  path: string,
  etag: string | undefined,
): Promise<CampaignSheetResult> {
  const headers: Record<string, string> = etag === undefined ? {} : { 'if-none-match': etag };
  const result = await caller.callConditional(path, parseSheet, { headers });
  return result.notModified
    ? result
    : { notModified: false, sheet: result.value, etag: result.etag };
}

function memberPath(campaignId: string, userId: string, action: string): string {
  return `/campaigns/${encodeURIComponent(campaignId)}/members/${encodeURIComponent(userId)}/${action}`;
}
