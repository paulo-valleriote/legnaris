import { useId, useState } from 'react';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';

interface PreviewSheet {
  readonly name: string;
  readonly player: string;
}

const PREVIEW_SHEETS: readonly PreviewSheet[] = [
  { name: 'Mira Thornfield', player: 'sam' },
  { name: 'Odo Brightwater', player: 'rin' },
];

const PREVIEW_NPC = 'Goblin Boss';

const MASKED_INVITE_CODE = '•'.repeat(24);

export function CampaignPreview() {
  const [revealed, setRevealed] = useState(false);
  const [notice, setNotice] = useState('');
  const inviteId = useId();
  const sheetsId = useId();
  const npcsId = useId();

  const toggle = () => {
    const next = !revealed;
    setRevealed(next);
    setNotice(message(next ? 'campaign.npcRevealedNotice' : 'campaign.npcHiddenNotice'));
  };

  return (
    <div
      className="lg-gm-table"
      role="group"
      aria-label={message('landing.gmPreviewLabel')}
      data-testid="landing-gm-preview"
    >
      <div className="lg-gm-table__column">
        <h3 className="lg-gm-table__label" id={inviteId}>
          {messageWith('landing.gmInviteLabel', {
            campaign: message('landing.gmPreviewCampaign'),
          })}
        </h3>
        <div className="lg-gm-table__content">
          <div className="lg-gm-table__invite">
            <span className="lg-gm-table__code" aria-hidden="true">
              {MASKED_INVITE_CODE}
            </span>
            <span className="lg-landing__visually-hidden">{message('landing.gmInviteHidden')}</span>
          </div>
        </div>
        <div className="lg-gm-table__caption">
          <p className="lg-gm-table__caption-title">{message('landing.gm1Title')}</p>
          <p className="lg-gm-table__caption-body">{message('landing.gm1Body')}</p>
        </div>
      </div>

      <div className="lg-gm-table__column">
        <h3 className="lg-gm-table__label" id={sheetsId}>
          {message('campaign.sheetsHeading')}
        </h3>
        <div className="lg-gm-table__content">
          <ul className="lg-gm-table__list" aria-labelledby={sheetsId}>
            {PREVIEW_SHEETS.map((sheet) => (
              <li className="lg-gm-table__row" key={sheet.name}>
                <span className="lg-gm-table__name">{sheet.name}</span>
                <span className="lg-gm-table__meta">
                  {messageWith('campaign.playedBy', { name: sheet.player })}
                </span>
              </li>
            ))}
          </ul>
        </div>
        <div className="lg-gm-table__caption">
          <p className="lg-gm-table__caption-title">{message('landing.gm2Title')}</p>
          <p className="lg-gm-table__caption-body">{message('landing.gm2Body')}</p>
        </div>
      </div>

      <div className="lg-gm-table__column">
        <h3 className="lg-gm-table__label" id={npcsId}>
          {message('campaign.npcsHeading')}
        </h3>
        <div className="lg-gm-table__content">
          <ul className="lg-gm-table__list" aria-labelledby={npcsId}>
            <li className="lg-gm-table__row lg-gm-table__row--npc">
              <span className="lg-gm-table__name">{PREVIEW_NPC}</span>
              <span
                className={`lg-gm-table__visibility${
                  revealed ? ' lg-gm-table__visibility--on' : ''
                }`}
                data-testid="landing-gm-preview-visibility"
              >
                {message(revealed ? 'campaign.npcVisible' : 'campaign.npcHidden')}
              </span>
            </li>
          </ul>
          <Button
            className="lg-gm-table__toggle"
            variant="outline"
            size="sm"
            label={message(revealed ? 'campaign.hideNpcAction' : 'campaign.revealNpcAction')}
            name={messageWith(
              revealed ? 'campaign.hideNpcAccessible' : 'campaign.revealNpcAccessible',
              { name: PREVIEW_NPC },
            )}
            ariaPressed={revealed}
            onClick={toggle}
          />
          <p className="lg-gm-table__notice" role="status" aria-live="polite" aria-atomic="true">
            {notice}
          </p>
        </div>
        <div className="lg-gm-table__caption">
          <p className="lg-gm-table__caption-title">{message('landing.gm3Title')}</p>
          <p className="lg-gm-table__caption-body">{message('landing.gm3Body')}</p>
        </div>
      </div>
    </div>
  );
}
