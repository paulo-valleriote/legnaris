import type { Campaign } from '../api/models/campaign';
import type { SheetKind } from '../api/models/plan';
import { useTemplateDetails } from '../catalog/queries';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { allowedKindsFor } from './campaign_view';
import { SectionHeading } from './section_heading';

export interface CreateTarget {
  readonly templateId: string;
  readonly kinds: readonly SheetKind[];
}

interface EligibleTemplate {
  readonly templateId: string;
  readonly name: string;
  readonly kinds: readonly SheetKind[];
}

function useEligibleTemplates(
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

export function CreateSheetsSection({
  campaign,
  viewerRole,
  onOpen,
}: {
  campaign: Campaign;
  viewerRole: Campaign['viewerRole'];
  onOpen: (target: CreateTarget) => void;
}) {
  const eligible = useEligibleTemplates(campaign.templateIds, viewerRole);
  const gm = viewerRole === 'gm';
  if (eligible.length === 0) {
    return null;
  }
  const headingId = gm ? 'campaign-create-npc-heading' : 'campaign-create-character-heading';

  return (
    <section className="lg-campaign__section" aria-labelledby={headingId}>
      <SectionHeading
        id={headingId}
        label={message(gm ? 'campaign.createNpcHeading' : 'campaign.createCharacterHeading')}
      />
      <ul className="lg-campaign__create-list">
        {eligible.map((template) => {
          const name = template.name === '' ? template.templateId : template.name;
          return (
            <li className="lg-campaign__create-row" key={template.templateId}>
              <span className="lg-campaign__create-name">{name}</span>
              <Button
                variant="outline"
                label={message(gm ? 'campaign.newNpc' : 'campaign.newCharacter')}
                name={messageWith(gm ? 'campaign.newNpcFor' : 'campaign.newCharacterFor', { name })}
                onClick={() => onOpen({ templateId: template.templateId, kinds: template.kinds })}
              />
            </li>
          );
        })}
      </ul>
    </section>
  );
}
