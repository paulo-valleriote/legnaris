import type { Campaign } from '../api/models/campaign';
import type { SheetKind } from '../api/models/plan';
import { useTemplateDetails } from '../catalog/queries';
import { allowedKindsFor } from './campaign_view';

export interface CreateTarget {
  readonly templateId: string;
  readonly kinds: readonly SheetKind[];
}

export interface EligibleTemplate {
  readonly templateId: string;
  readonly name: string;
  readonly kinds: readonly SheetKind[];
}

export function useTemplatesPending(templateIds: readonly string[]): boolean {
  return useTemplateDetails(templateIds).some((query) => query.isPending);
}

export function useEligibleTemplates(
  templateIds: readonly string[],
  role: Campaign['viewerRole'],
): EligibleTemplate[] {
  const details = useTemplateDetails(templateIds);
  return details.flatMap((query, index) => {
    const templateId = templateIds[index];
    if (query.data === undefined || templateId === undefined) {
      return [];
    }
    const kinds = allowedKindsFor(query.data.kinds, role);
    if (kinds.length === 0) {
      return [];
    }
    return [{ templateId, name: query.data.name, kinds }];
  });
}
