import type { MemberAction } from '../api/client';
import type { Campaign, CampaignMember } from '../api/models/campaign';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { isSelf, memberActions } from './campaign_view';
import { roleText } from './campaigns_screen';

export function memberName(member: CampaignMember): string {
  return member.username === '' ? message('campaign.unnamed') : member.username;
}

export function MemberRow({
  campaign,
  member,
  onAction,
}: {
  campaign: Campaign;
  member: CampaignMember;
  onAction: (action: MemberAction | 'remove') => void;
}) {
  const name = memberName(member);
  const actions = memberActions(campaign, member);
  const labels: Record<MemberAction | 'remove', string> = {
    promote: message('campaign.promote'),
    demote: message('campaign.demote'),
    remove: message('campaign.remove'),
  };

  return (
    <li className="lg-campaign__row">
      <div className="lg-campaign__member">
        <span className="lg-campaign__name">
          {name}
          {isSelf(campaign, member) ? ` (${message('campaign.you')})` : ''}
        </span>
        <span className="lg-campaign__meta">
          {roleText(member.role, member.owner)} ·{' '}
          {member.characterName === ''
            ? message('campaign.noCharacter')
            : messageWith('campaign.characterName', { name: member.characterName })}
        </span>
      </div>
      {actions.length === 0 ? null : (
        <div className="lg-campaign__actions">
          {actions.map((action) => (
            <Button
              key={action}
              variant={action === 'remove' ? 'danger' : 'outline'}
              size="sm"
              label={labels[action]}
              name={`${labels[action]} ${name}`}
              onClick={() => onAction(action)}
            />
          ))}
        </div>
      )}
    </li>
  );
}
