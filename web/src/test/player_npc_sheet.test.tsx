import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import { message } from '../l10n/strings';
import {
  CAMPAIGN_ID,
  SHEET_ID,
  baseRoutes,
  campaignView,
  clientFor,
  ok,
  scripted,
} from './campaign_helpers';
import { renderApp } from './render';

const DETAIL = `/campaigns/${CAMPAIGN_ID}`;
const NPC = `${DETAIL}/npcs/${SHEET_ID}`;

function playerView() {
  return campaignView({
    viewer_role: 'player',
    viewer_owner: false,
  });
}

describe('player NPC and Enemy route (LGN-527)', () => {
  it('Edge: a player opening the NPC route gets the no-access state without reading the sheet', async () => {
    const script = scripted([
      ...baseRoutes(),
      { method: 'GET', path: DETAIL, respond: () => ok(playerView()) },
    ]);
    renderApp(NPC, { client: clientFor(script.transport) });

    expect(await screen.findByText(message('gm.npcNoAccess'))).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: message('campaign.npcLinkLabel') }),
    ).toBeInTheDocument();
    expect(document.querySelectorAll('h1')).toHaveLength(1);
    expect(script.calls('GET', NPC)).toHaveLength(0);
    expect(document.querySelector(`.lg-trail a[href="${DETAIL}"]`)).not.toBeNull();
  });
});
