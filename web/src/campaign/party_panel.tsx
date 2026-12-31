import type { Campaign } from '../api/models/campaign';
import { message } from '../l10n/strings';
import { partyMembers } from './campaign_view';
import { roleText } from './campaigns_screen';
import { memberName } from './member_list';

export function PartyPanel({ campaign }: { campaign: Campaign }) {
  return (
    <section className="lg-campaign__box" aria-labelledby="campaign-party-heading">
      <h2 className="lg-campaign__heading" id="campaign-party-heading">
        {message('campaign.partyHeading')}
      </h2>
      <ul className="lg-campaign__list" aria-labelledby="campaign-party-heading">
        {partyMembers(campaign).map((member) => {
          const player = member.role === 'player';
          const character = player && member.characterName !== '';
          return (
            <li className="lg-campaign__entry" key={member.userId}>
              <span
                className={
                  player && !character
                    ? 'lg-campaign__name lg-campaign__name--none'
                    : 'lg-campaign__name'
                }
              >
                {player
                  ? character
                    ? member.characterName
                    : message('campaign.partyNoCharacter')
                  : memberName(member)}
              </span>
              <span className="lg-campaign__meta">
                {player ? memberName(member) : roleText(member.role, member.owner)}
              </span>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
