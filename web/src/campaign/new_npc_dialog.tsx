import { useState } from 'react';
import type { Campaign } from '../api/models/campaign';
import type { SheetKind } from '../api/models/plan';
import type { Sheet } from '../api/models/sheet';
import { CreateSheetDialog } from '../catalog/create_sheet_dialog';
import { message } from '../l10n/strings';
import { useCompactNav } from '../shell/compact_nav';
import { Dialog } from '../ui/dialog';
import { useEligibleTemplates, useTemplatesPending } from './eligible_templates';
import { LinkNpcForm } from './npc_section';

export function NewNpcDialog({
  campaign,
  disabled,
  pending,
  error,
  onLink,
  onCreated,
  onClose,
}: {
  campaign: Campaign;
  disabled: boolean;
  pending: boolean;
  error: string | undefined;
  onLink: (sheetId: string) => void;
  onCreated: (sheet: Sheet, kind: SheetKind) => Promise<void>;
  onClose: () => void;
}) {
  const compact = useCompactNav();
  const templates = useEligibleTemplates(campaign.templateIds, 'gm');
  const loading = useTemplatesPending(campaign.templateIds);
  const [choice, setChoice] = useState('');
  const [ready, setReady] = useState(false);
  if (!ready && !loading) {
    setReady(true);
  }
  const chosen = templates.find((template) => template.templateId === choice) ?? templates[0];
  const placement = compact ? 'bottom' : 'center';
  const link = (creating: boolean) => (
    <div className="lg-campaign__chooser-more lg-campaign__chooser-group">
      <p className="lg-campaign__meta">{message('campaign.orLinkExisting')}</p>
      <LinkNpcForm
        campaign={campaign}
        disabled={disabled || creating}
        pending={pending}
        error={error}
        onSubmit={onLink}
      />
    </div>
  );

  if (!ready) {
    return null;
  }

  if (chosen === undefined) {
    return (
      <Dialog
        open
        title={message('campaign.newNpc')}
        closeLabel={message('common.close')}
        placement={placement}
        onClose={onClose}
      >
        {link(false)}
      </Dialog>
    );
  }

  return (
    <CreateSheetDialog
      title={message('campaign.newNpc')}
      placement={placement}
      templateId={chosen.templateId}
      templateChoice={
        templates.length < 2
          ? undefined
          : {
              options: templates.map((template) => ({
                value: template.templateId,
                label: template.name === '' ? template.templateId : template.name,
              })),
              onChange: setChoice,
            }
      }
      allowedKinds={chosen.kinds}
      campaignId={campaign.id}
      onClose={onClose}
      onCreated={onCreated}
      submitBlocked={pending}
      extra={link}
    />
  );
}
