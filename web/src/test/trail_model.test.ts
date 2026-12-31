import { describe, expect, it } from 'vitest';
import type { TrailLabels, TrailNames } from '../shell/trail_model';
import { campaignOfSheet, switchableEntity, trailFor } from '../shell/trail_model';

const labels: TrailLabels = {
  sheets: 'Sheets',
  campaigns: 'Campaigns',
  sheet: 'Sheet',
  campaign: 'Campaign',
  npc: 'NPC or enemy',
  generate: 'Generate character',
  account: 'Account',
  plans: 'Plans',
  feedback: 'Feedback',
  join: 'Join a campaign',
  notFound: 'Page not found',
};

const none: TrailNames = {};

describe('trailFor: root screens', () => {
  it('Happy path: the Sheets and Campaigns roots keep their own title and both root links', () => {
    expect(trailFor('/sheets', none, labels)).toEqual({ kind: 'roots' });
    expect(trailFor('/campaigns', none, labels)).toEqual({ kind: 'roots' });
  });

  it('Edge: a trailing slash or a query string does not change the root', () => {
    expect(trailFor('/sheets/', none, labels)).toEqual({ kind: 'roots' });
  });
});

describe('trailFor: a user sheet is always under Sheets', () => {
  it('Happy path: the sheet level is the live sheet name under Sheets', () => {
    const names = { sheet: { id: 'abc', name: 'Caelen Thornwood' } };
    expect(trailFor('/sheets/abc', names, labels)).toEqual({
      kind: 'path',
      levels: [
        { label: 'Sheets', to: '/sheets' },
        { label: 'Caelen Thornwood', live: true, entity: { kind: 'sheet', id: 'abc' } },
      ],
    });
  });

  it('Edge: a deep link with no live name shows the fallback label', () => {
    expect(trailFor('/sheets/abc', none, labels)).toEqual({
      kind: 'path',
      levels: [
        { label: 'Sheets', to: '/sheets' },
        { label: 'Sheet', entity: { kind: 'sheet', id: 'abc' } },
      ],
    });
  });

  it('Edge: a live name for another sheet id is ignored', () => {
    const names = { sheet: { id: 'other', name: 'Old Harrow' } };
    const shape = trailFor('/sheets/abc', names, labels);
    expect(shape).toMatchObject({ kind: 'path', levels: [{}, { label: 'Sheet' }] });
  });

  it('Edge: a blank live name falls back instead of an empty level', () => {
    const names = { sheet: { id: 'abc', name: '   ' } };
    const shape = trailFor('/sheets/abc', names, labels);
    expect(shape).toMatchObject({ kind: 'path', levels: [{}, { label: 'Sheet' }] });
  });

  it('Edge: a 100-character name is passed through whole for the bar to clip', () => {
    const long = 'x'.repeat(100);
    const names = { sheet: { id: 'abc', name: long } };
    expect(trailFor('/sheets/abc', names, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, { label: long }],
    });
  });

  it('Happy path: Generate is one level under Sheets and has no entity to switch', () => {
    expect(trailFor('/generate/5e_character', none, labels)).toEqual({
      kind: 'path',
      levels: [{ label: 'Sheets', to: '/sheets' }, { label: 'Generate character' }],
    });
  });
});

describe('trailFor: campaigns', () => {
  it('Happy path: a campaign is one level under Campaigns, named live', () => {
    const names = { campaign: { id: 'c1', name: 'The Sunken Keep' } };
    expect(trailFor('/campaigns/c1', names, labels)).toEqual({
      kind: 'path',
      levels: [
        { label: 'Campaigns', to: '/campaigns' },
        { label: 'The Sunken Keep', live: true, entity: { kind: 'campaign', id: 'c1' } },
      ],
    });
  });

  it('Edge: a campaign deep link with no name shows the fallback', () => {
    expect(trailFor('/campaigns/c1', none, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, { label: 'Campaign' }],
    });
  });

  it('Happy path: a player sheet is Campaigns / campaign / sheet, with the campaign linked', () => {
    const names = {
      campaign: { id: 'c1', name: 'The Sunken Keep' },
      sheet: { id: 's1', name: 'Caelen Thornwood' },
    };
    expect(trailFor('/campaigns/c1/sheets/s1', names, labels)).toEqual({
      kind: 'path',
      levels: [
        { label: 'Campaigns', to: '/campaigns' },
        {
          label: 'The Sunken Keep',
          live: true,
          to: '/campaigns/c1',
          entity: { kind: 'campaign', id: 'c1' },
        },
        { label: 'Caelen Thornwood', live: true, entity: { kind: 'sheet', id: 's1' } },
      ],
    });
  });

  it('Happy path: an NPC uses the NPC fallback when its name is not known yet', () => {
    expect(trailFor('/campaigns/c1/npcs/n1', none, labels)).toEqual({
      kind: 'path',
      levels: [
        { label: 'Campaigns', to: '/campaigns' },
        { label: 'Campaign', to: '/campaigns/c1', entity: { kind: 'campaign', id: 'c1' } },
        { label: 'NPC or enemy', entity: { kind: 'sheet', id: 'n1' } },
      ],
    });
  });

  it('Edge: a sheet name for the NPC id is used once the NPC is loaded', () => {
    const names = { sheet: { id: 'n1', name: 'Old Harrow' } };
    expect(trailFor('/campaigns/c1/npcs/n1', names, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, {}, { label: 'Old Harrow' }],
    });
  });
});

describe('trailFor: single-level screens', () => {
  it('Happy path: Account, Plans and Join show one level', () => {
    expect(trailFor('/account', none, labels)).toEqual({
      kind: 'single',
      level: { label: 'Account' },
    });
    expect(trailFor('/plans', none, labels)).toEqual({ kind: 'single', level: { label: 'Plans' } });
    expect(trailFor('/join/ABC123', none, labels)).toEqual({
      kind: 'single',
      level: { label: 'Join a campaign' },
    });
  });

  it('Error: an unknown path shows Not found as its single level', () => {
    expect(trailFor('/nowhere/at/all', none, labels)).toEqual({
      kind: 'single',
      level: { label: 'Page not found' },
    });
  });

  it('Edge: a bare slash without a session route is not treated as a root', () => {
    expect(trailFor('/', none, labels)).toEqual({
      kind: 'single',
      level: { label: 'Page not found' },
    });
  });
});

describe('trailFor: Generate uses the live title of the kind being generated', () => {
  it('Happy path: a live generate title replaces the default label for the same template', () => {
    const names = { generate: { id: '5e_npc', name: 'Generate an NPC' } };
    expect(trailFor('/generate/5e_npc', names, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, { label: 'Generate an NPC' }],
    });
  });

  it('Edge: a live generate title for another template is ignored', () => {
    const names = { generate: { id: 'other', name: 'Generate an NPC' } };
    expect(trailFor('/generate/5e_npc', names, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, { label: 'Generate character' }],
    });
  });
});

describe('trailFor: ids in the path are decoded once and encoded in links', () => {
  it('Edge: a bare percent sign in an id is matched without throwing and keeps the router id', () => {
    expect(() => trailFor('/sheets/100%', none, labels)).not.toThrow();
    expect(trailFor('/sheets/100%', none, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, { entity: { kind: 'sheet', id: '100%' } }],
    });
  });

  it('Edge: a double-encoded id is passed through exactly as the router matches it', () => {
    expect(trailFor('/sheets/%2525', none, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, { entity: { kind: 'sheet', id: '%2525' } }],
    });
  });

  it('Edge: a campaign id with a slash is encoded in the parent link', () => {
    expect(trailFor('/campaigns/a%2Fb/sheets/s1', none, labels)).toMatchObject({
      kind: 'path',
      levels: [{}, { to: '/campaigns/a%2Fb' }, {}],
    });
  });
});

describe('switchableEntity: which level gets a chevron', () => {
  const sheets = { label: 'Sheets', to: '/sheets' };
  const sheet = { label: 'Aelindra', entity: { kind: 'sheet' as const, id: 's1' } };
  const campaigns = { label: 'Campaigns', to: '/campaigns' };
  const campaign = { label: 'The Keep', entity: { kind: 'campaign' as const, id: 'c1' } };
  const parent = {
    label: 'The Keep',
    to: '/campaigns/c1',
    entity: { kind: 'campaign' as const, id: 'c1' },
  };
  const child = { label: 'Brunhild', entity: { kind: 'sheet' as const, id: 's2' } };

  it('Happy path: the own-sheet level and a campaign level are switchable', () => {
    expect(switchableEntity([sheets, sheet], 1)).toEqual({ kind: 'sheet', id: 's1' });
    expect(switchableEntity([campaigns, campaign], 1)).toEqual({ kind: 'campaign', id: 'c1' });
  });

  it('Happy path: a campaign parent and the sheet under it in a nested path are switchable', () => {
    const levels = [campaigns, parent, child];
    expect(switchableEntity(levels, 1)).toEqual({ kind: 'campaign', id: 'c1' });
    expect(switchableEntity(levels, 2)).toEqual(child.entity);
    expect(campaignOfSheet(levels, 2)).toBe('c1');
    expect(campaignOfSheet(levels, 1)).toBeUndefined();
  });

  it('Edge: a sheet under a non-campaign parent, or a deeper path, has no switcher', () => {
    expect(switchableEntity([sheets, sheet, { label: 'x' }], 2)).toBeUndefined();
    expect(switchableEntity([sheets, { label: 'x' }, child], 2)).toBeUndefined();
    expect(campaignOfSheet([sheets, sheet, child], 2)).toBeUndefined();
    expect(switchableEntity([campaigns, parent, child, child], 2)).toBeUndefined();
  });

  it('Edge: root links, generate and single pages have no switcher', () => {
    expect(switchableEntity([sheets], 0)).toBeUndefined();
    expect(switchableEntity([sheets, { label: 'Generate character' }], 1)).toBeUndefined();
    expect(switchableEntity([{ label: 'Account' }], 0)).toBeUndefined();
  });

  it('Edge: an index past the end has no switcher', () => {
    expect(switchableEntity([sheets, sheet], 5)).toBeUndefined();
  });
});
