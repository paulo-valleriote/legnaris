import { drift, isPlainObject, requireString } from '../parse';
import { CAMPAIGN_ROLES } from './campaign';
import type { CampaignRole } from './campaign';

export interface SheetCampaign {
  readonly id: string;
  readonly name: string;
  readonly role: CampaignRole;
}

export function parseSheetCampaigns(payload: unknown): SheetCampaign[] {
  if (!Array.isArray(payload)) {
    throw drift('sheet campaigns are not an array');
  }
  return payload.map((entry) => {
    if (!isPlainObject(entry)) {
      throw drift('sheet campaign is not an object');
    }
    const role = requireString(entry, 'role');
    const match = CAMPAIGN_ROLES.find((candidate) => candidate === role);
    if (match === undefined) {
      throw drift('sheet campaign "role" is not a known value');
    }
    return {
      id: requireString(entry, 'id'),
      name: requireString(entry, 'name'),
      role: match,
    };
  });
}
