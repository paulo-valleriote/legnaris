import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { useSheetCampaigns } from './use_sheet_campaigns';
import './sheet_campaign_button.css';

export function SheetCampaignButton({ sheetId }: { readonly sheetId: string | undefined }) {
  const campaigns = useSheetCampaigns(sheetId);
  const navigate = useNavigate();
  const [choosing, setChoosing] = useState(false);
  const list = campaigns.data ?? [];

  if (campaigns.isPending || campaigns.isError || list.length === 0) {
    return null;
  }

  const open = (campaignId: string) => {
    setChoosing(false);
    navigate(`/campaigns/${encodeURIComponent(campaignId)}`);
  };

  const only = list[0];
  if (list.length === 1 && only !== undefined) {
    return (
      <Button
        variant="ghost"
        size="sm"
        label={message('sheet.openCampaign')}
        onClick={() => open(only.id)}
      >
        {message('sheet.campaignButton')}
      </Button>
    );
  }

  return (
    <>
      <Button
        variant="ghost"
        size="sm"
        label={message('sheet.openCampaign')}
        aria-haspopup="dialog"
        aria-expanded={choosing}
        onClick={() => setChoosing(true)}
      >
        {message('sheet.campaignButton')}
      </Button>
      <Dialog
        open={choosing}
        title={message('sheet.chooseCampaign')}
        description={message('sheet.chooseCampaignHint')}
        closeLabel={message('common.close')}
        onClose={() => setChoosing(false)}
      >
        <ul className="lg-sheet-campaigns">
          {list.map((campaign) => (
            <li key={campaign.id}>
              <button
                type="button"
                className="lg-sheet-campaigns__choice"
                onClick={() => open(campaign.id)}
              >
                <span className="lg-sheet-campaigns__name">{campaign.name}</span>
                <span className="lg-sheet-campaigns__role">
                  {message(campaign.role === 'gm' ? 'campaigns.roleGm' : 'campaigns.rolePlayer')}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </Dialog>
    </>
  );
}
