import { useEffect, useRef } from 'react';
import { Link } from 'react-router-dom';
import type { MemberAction } from '../api/client';
import { failureCopy } from '../api/error_mapper';
import type { Campaign, CampaignMember } from '../api/models/campaign';
import { message, messageWith } from '../l10n/strings';
import { ErrorState } from '../ui/state';
import { SheetMoreMenu } from '../ui/sheet_more_menu';
import { useCampaignSheets } from './campaign_queries';
import { hasNoPlayers, isSelf, memberActions, partyOrder } from './campaign_view';
import { roleText } from './campaigns_screen';
import { InviteCard } from './invite_panel';
import { SectionHeading } from './section_heading';

const HEADING_ID = 'campaign-party-heading';

export function memberName(member: CampaignMember): string {
  return member.username === '' ? message('campaign.unnamed') : member.username;
}

export function PartyStrip({
  campaign,
  pending,
  onAction,
}: {
  campaign: Campaign;
  pending: boolean;
  onAction: (member: CampaignMember, action: MemberAction | 'remove') => void;
}) {
  const sheets = useCampaignSheets(campaign.id, true);
  const headingRef = useRef<HTMLDivElement>(null);
  const inviteHeadingRef = useRef<HTMLHeadingElement>(null);
  const removingRef = useRef<string | undefined>(undefined);
  const members = partyOrder(campaign.members);

  useEffect(() => {
    const removing = removingRef.current;
    if (removing !== undefined && !campaign.members.some((member) => member.userId === removing)) {
      removingRef.current = undefined;
      if (document.activeElement === document.body) {
        (headingRef.current ?? inviteHeadingRef.current)?.focus();
      }
    }
  }, [campaign.members]);

  const labels: Record<MemberAction | 'remove', string> = {
    promote: message('campaign.promote'),
    demote: message('campaign.demote'),
    remove: message('campaign.remove'),
  };

  if (hasNoPlayers(campaign)) {
    return <InviteCard campaign={campaign} headingRef={inviteHeadingRef} />;
  }

  return (
    <section className="lg-campaign__section" aria-labelledby={HEADING_ID}>
      <div ref={headingRef} tabIndex={-1}>
        <SectionHeading
          id={HEADING_ID}
          label={message('campaign.partyHeading')}
          count={members.length}
        />
      </div>
      {sheets.isError ? <ErrorState message={failureCopy(sheets.error)} /> : null}
      <ul className="lg-campaign__strip" aria-labelledby={HEADING_ID}>
        {members.map((member) => {
          const gm = member.role === 'gm';
          const username = memberName(member);
          const you = isSelf(campaign, member) ? ` (${message('campaign.you')})` : '';
          const sheet = gm ? undefined : sheets.data?.find((s) => s.ownerId === member.userId);
          const character = member.characterName || sheet?.name || '';
          const empty = !gm && character === '';
          const title = gm
            ? `${username}${you}`
            : character || message('campaign.partyNoCharacter');
          const actions = memberActions(campaign, member);
          return (
            <li
              key={member.userId}
              className={`lg-campaign__pc${gm ? ' lg-campaign__pc--gm' : ''}${
                empty ? ' lg-campaign__pc--empty' : ''
              }`}
            >
              <div className="lg-campaign__member">
                {sheet === undefined ? (
                  <span className={`lg-campaign__name${empty ? ' lg-campaign__name--none' : ''}`}>
                    {title}
                  </span>
                ) : (
                  <Link
                    className="lg-campaign__name lg-campaign__pc-link"
                    to={`/campaigns/${campaign.id}/sheets/${sheet.id}`}
                    aria-label={messageWith('campaign.openSheet', { name: title })}
                  >
                    {title}
                  </Link>
                )}
                <span className="lg-campaign__meta">
                  {gm ? roleText(member.role, member.owner) : username}
                </span>
              </div>
              {actions.length === 0 ? null : (
                <SheetMoreMenu
                  label={messageWith('sheets.moreFor', { name: username })}
                  busy={false}
                  actions={actions.map((action) => ({
                    id: action,
                    label: labels[action],
                    danger: action === 'remove',
                    disabled: pending,
                    onSelect: () => {
                      removingRef.current = action === 'remove' ? member.userId : undefined;
                      onAction(member, action);
                    },
                  }))}
                />
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
