import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import type { CreateTarget, EligibleTemplate } from './create_sheets_section';

export function NewCharacterButtons({
  templates,
  onOpen,
}: {
  templates: readonly EligibleTemplate[];
  onOpen: (target: CreateTarget) => void;
}) {
  return templates.map((template) => {
    const name = template.name === '' ? template.templateId : template.name;
    const accessible = messageWith('campaign.newCharacterFor', { name });
    return (
      <Button
        key={template.templateId}
        variant="outline"
        label={templates.length > 1 ? accessible : message('campaign.newCharacter')}
        name={accessible}
        onClick={() => onOpen({ templateId: template.templateId, kinds: template.kinds })}
      />
    );
  });
}
