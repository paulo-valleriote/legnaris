import { describe, expect, it } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message, messageWith } from '../l10n/strings';
import { CampaignPreview } from '../landing/campaign_preview';

const MASKED_CODE_LENGTH = 24;

function preview() {
  return screen.getByTestId('landing-gm-preview');
}

function revealButton() {
  return within(preview()).getByRole('button', {
    name: messageWith('campaign.revealNpcAccessible', { name: 'Goblin Boss' }),
  });
}

function hideButton() {
  return within(preview()).getByRole('button', {
    name: messageWith('campaign.hideNpcAccessible', { name: 'Goblin Boss' }),
  });
}

function notice() {
  return within(preview()).getByRole('status');
}

function maskedCode() {
  return preview().querySelector('.lg-gm-table__code');
}

describe('the landing Campaign preview', () => {
  it('Edge: the invite code is masked, exposes no alphanumeric code and hides its bullets', () => {
    render(<CampaignPreview />);

    const code = maskedCode();
    expect(code).not.toBeNull();
    expect(code).toHaveTextContent('•'.repeat(MASKED_CODE_LENGTH));
    expect(code!.textContent).not.toMatch(/[A-Za-z0-9]/);
    expect(code).toHaveAttribute('aria-hidden', 'true');
    expect(within(preview()).getByText(message('landing.gmInviteHidden'))).toHaveClass(
      'lg-landing__visually-hidden',
    );
  });

  it('Edge: the table draws no ordered list and no numbered step', () => {
    render(<CampaignPreview />);

    expect(preview().querySelector('ol')).toBeNull();
    expect(preview().querySelector('.lg-landing__step-item')).toBeNull();
    expect(preview()).not.toHaveTextContent('01');
  });

  it('Edge: the NPC starts hidden from players with an empty notice', () => {
    render(<CampaignPreview />);

    expect(screen.getByTestId('landing-gm-preview-visibility')).toHaveTextContent(
      message('campaign.npcHidden'),
    );
    expect(revealButton()).toHaveAttribute('aria-pressed', 'false');
    expect(revealButton()).toHaveTextContent(message('campaign.revealNpcAction'));
    expect(notice()).toBeEmptyDOMElement();
  });

  it('Happy path: it shows three labelled columns with their captions', () => {
    render(<CampaignPreview />);

    expect(preview()).toHaveAccessibleName(message('landing.gmPreviewLabel'));

    const inviteHeading = within(preview()).getByRole('heading', {
      level: 3,
      name: messageWith('landing.gmInviteLabel', {
        campaign: message('landing.gmPreviewCampaign'),
      }),
    });
    const sheetsHeading = within(preview()).getByRole('heading', {
      level: 3,
      name: message('campaign.sheetsHeading'),
    });
    const npcsHeading = within(preview()).getByRole('heading', {
      level: 3,
      name: message('campaign.npcsHeading'),
    });

    expect(inviteHeading).toBeInTheDocument();
    expect(sheetsHeading).toBeInTheDocument();
    expect(npcsHeading).toBeInTheDocument();

    const sheets = within(preview()).getByRole('list', {
      name: message('campaign.sheetsHeading'),
    });
    expect(within(sheets).getAllByRole('listitem')).toHaveLength(2);
    expect(within(sheets).getByText('Mira Thornfield')).toBeInTheDocument();
    expect(within(sheets).getByText('Odo Brightwater')).toBeInTheDocument();
    expect(
      within(sheets).getByText(messageWith('campaign.playedBy', { name: 'sam' })),
    ).toBeInTheDocument();
    expect(
      within(preview()).getByRole('list', { name: message('campaign.npcsHeading') }),
    ).toBeInTheDocument();

    expect(within(preview()).getByText(message('landing.gm1Title'))).toBeInTheDocument();
    expect(within(preview()).getByText(message('landing.gm2Title'))).toBeInTheDocument();
    expect(within(preview()).getByText(message('landing.gm3Title'))).toBeInTheDocument();
  });

  it('Happy path: revealing the NPC shows it to players and announces it', async () => {
    const user = userEvent.setup();
    render(<CampaignPreview />);

    await user.click(revealButton());

    expect(screen.getByTestId('landing-gm-preview-visibility')).toHaveTextContent(
      message('campaign.npcVisible'),
    );
    expect(hideButton()).toHaveAttribute('aria-pressed', 'true');
    expect(hideButton()).toHaveTextContent(message('campaign.hideNpcAction'));
    expect(notice()).toHaveTextContent(message('campaign.npcRevealedNotice'));
    expect(notice()).toHaveAttribute('aria-live', 'polite');
  });

  it('Edge: hiding the NPC again puts it back and announces the change', async () => {
    const user = userEvent.setup();
    render(<CampaignPreview />);

    await user.click(revealButton());
    await user.click(hideButton());

    expect(screen.getByTestId('landing-gm-preview-visibility')).toHaveTextContent(
      message('campaign.npcHidden'),
    );
    expect(revealButton()).toHaveAttribute('aria-pressed', 'false');
    expect(notice()).toHaveTextContent(message('campaign.npcHiddenNotice'));
  });

  it('Edge: the toggle works from the keyboard', async () => {
    const user = userEvent.setup();
    render(<CampaignPreview />);

    revealButton().focus();
    await user.keyboard('{Enter}');

    expect(hideButton()).toHaveAttribute('aria-pressed', 'true');
  });
});
