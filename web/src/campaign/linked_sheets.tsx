import { Link } from 'react-router-dom';
import { failureCopy } from '../api/error_mapper';
import type { Campaign } from '../api/models/campaign';
import { message, messageWith } from '../l10n/strings';
import { ChevronRightIcon } from '../ui/icons';
import { EmptyState, ErrorState } from '../ui/state';
import { useCampaignSheets } from './campaign_queries';
import { memberUsername } from './campaign_view';
import { updatedText } from './campaigns_screen';
import { ListLoading } from './section_heading';

export function LinkedSheets({ campaign }: { campaign: Campaign }) {
  const campaignId = campaign.id;
  const sheets = useCampaignSheets(campaignId, true);

  if (sheets.isError) {
    return <ErrorState message={failureCopy(sheets.error)} />;
  }
  if (sheets.data === undefined) {
    return <ListLoading />;
  }
  if (sheets.data.length === 0) {
    return <EmptyState message={message('campaign.sheetsEmpty')} />;
  }

  return (
    <ul className="lg-campaign__cards" aria-label={message('campaign.sheetsHeading')}>
      {sheets.data.map((sheet) => {
        const player = memberUsername(campaign, sheet.ownerId);
        const updated = updatedText(sheet.updatedAt);
        return (
          <li className="lg-campaign__card" key={sheet.id}>
            <Link
              className="lg-campaign__card-title"
              to={`/campaigns/${campaignId}/sheets/${sheet.id}`}
              aria-label={messageWith('campaign.openSheet', { name: sheet.name })}
            >
              <span className="lg-campaign__card-name">{sheet.name}</span>
              <span className="lg-campaign__card-arrow">
                <ChevronRightIcon />
              </span>
            </Link>
            {player === undefined ? null : (
              <span className="lg-campaign__meta">
                {messageWith('campaign.playedBy', { name: player })}
              </span>
            )}
            {updated === undefined ? null : (
              <span className="lg-campaign__card-foot">{updated}</span>
            )}
          </li>
        );
      })}
    </ul>
  );
}
