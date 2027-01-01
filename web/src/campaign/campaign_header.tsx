import type { Campaign } from '../api/models/campaign';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { SettingsIcon } from '../ui/icons';
import { PageHeader } from '../ui/page_header';
import { canDeleteCampaign, hasNoPlayers } from './campaign_view';
import { roleText } from './campaigns_screen';
import { SETTINGS_PANEL_ID } from './campaign_settings';
import { INVITE_PANEL_ID } from './invite_panel';

export function CampaignHeader({
  campaign,
  inviteOpen,
  onToggleInvite,
  settingsOpen,
  onToggleSettings,
  leaveDisabled,
  onLeave,
}: {
  campaign: Campaign;
  inviteOpen: boolean;
  onToggleInvite: () => void;
  settingsOpen: boolean;
  onToggleSettings: () => void;
  leaveDisabled: boolean;
  onLeave: () => void;
}) {
  const owner = canDeleteCampaign(campaign);

  return (
    <PageHeader
      title={campaign.name}
      inTrail
      meta={
        <>
          <span className="lg-campaign__meta" data-testid="campaign-scope">
            {campaign.scopeName}
          </span>
          <span className="lg-campaigns__role">
            {roleText(campaign.viewerRole, campaign.viewerOwner)}
          </span>
        </>
      }
      actions={
        <>
          {owner ? null : (
            <Button
              variant="ghost"
              className="lg-campaign__leave"
              label={message('campaign.leave')}
              disabled={leaveDisabled}
              onClick={onLeave}
            />
          )}
          {campaign.viewerRole === 'gm' && !hasNoPlayers(campaign) ? (
            <Button
              label={message('invite.heading')}
              ariaExpanded={inviteOpen}
              ariaControls={INVITE_PANEL_ID}
              onClick={onToggleInvite}
            />
          ) : null}
          {owner ? (
            <Button
              variant="ghost"
              className="lg-campaign__gear"
              icon={<SettingsIcon />}
              name={message('campaign.settingsHeading')}
              title={message('campaign.settingsHeading')}
              ariaExpanded={settingsOpen}
              ariaControls={SETTINGS_PANEL_ID}
              onClick={onToggleSettings}
            >
              {null}
            </Button>
          ) : null}
        </>
      }
    />
  );
}
