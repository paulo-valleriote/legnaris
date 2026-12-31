import { describe, expect, it } from 'vitest';
import { phoneDestinations } from '../shell/trail_destinations';
import type { PhoneDestinationCopy } from '../shell/trail_destinations';
import type { TrailLevel } from '../shell/trail_model';

const copy: PhoneDestinationCopy = {
  backTo: (name) => `Back to ${name}`,
  sheets: 'Sheets',
  campaigns: 'Campaigns',
  account: 'Account',
  feedback: 'Send feedback',
};

const SHEETS: TrailLevel = { label: 'Sheets', to: '/sheets' };
const CAMPAIGNS: TrailLevel = { label: 'Campaigns', to: '/campaigns' };

function hrefs(levels: readonly TrailLevel[]): string[] {
  return phoneDestinations(levels, copy).map((row) => row.href);
}

describe('phone destinations', () => {
  it('Happy path: an inner sheet lists back, Sheets, Campaigns and Account, in that order', () => {
    const rows = phoneDestinations(
      [SHEETS, { label: 'Aelindra', entity: { kind: 'sheet', id: 'c1' } }],
      copy,
    );

    expect(rows.map((row) => row.label)).toEqual([
      'Back to Sheets',
      'Campaigns',
      'Account',
      'Send feedback',
    ]);
    expect(rows[0]?.href).toBe('/sheets');
  });

  it('Edge: an own sheet shows Sheets once, as the back row', () => {
    expect(hrefs([SHEETS, { label: 'x' }]).filter((href) => href === '/sheets')).toHaveLength(1);
  });

  it('Edge: a campaign detail shows Campaigns once, as the back row', () => {
    const rows = phoneDestinations([CAMPAIGNS, { label: 'Ember', to: '/campaigns/k1' }], copy);

    expect(rows.filter((row) => row.href === '/campaigns')).toHaveLength(1);
    expect(rows[0]?.label).toBe('Back to Campaigns');
  });

  it('Edge: a sheet inside a campaign keeps Sheets and Campaigns and names the campaign as back', () => {
    const rows = phoneDestinations(
      [CAMPAIGNS, { label: 'Ember Road', to: '/campaigns/k1' }, { label: 'Goblin' }],
      copy,
    );

    expect(rows.map((row) => row.label)).toEqual([
      'Back to Ember Road',
      'Sheets',
      'Campaigns',
      'Account',
      'Send feedback',
    ]);
  });

  it('Edge: a single-level screen with no parent still lists Sheets, Campaigns and Account', () => {
    expect(hrefs([{ label: 'Account' }])).toEqual([
      '/sheets',
      '/campaigns',
      '/account',
      '/feedback',
    ]);
  });

  it('Edge: a generate screen lists only the sheets parent once, then Campaigns and Account', () => {
    expect(hrefs([SHEETS, { label: 'Fighter' }])).toEqual([
      '/sheets',
      '/campaigns',
      '/account',
      '/feedback',
    ]);
  });

  it('Error: an empty level list yields the account and root destinations without a crash', () => {
    expect(hrefs([])).toEqual(['/sheets', '/campaigns', '/account', '/feedback']);
  });
});
