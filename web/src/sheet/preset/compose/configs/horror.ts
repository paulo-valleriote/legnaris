import type { PresetConfig, PresetPiece } from '../types';

const skillPaths = [
  'brawl',
  'dodge',
  'firearmHandgun',
  'firearmRifle',
  'stealth',
  'spot',
  'listen',
  'persuade',
  'insight',
  'firstAid',
  'drive',
  'knowledgeOccult',
].map((key) => ({ path: `skills.${key}` }));

const weaponPaths = ['weapon1', 'weapon2', 'weapon3'].map((key) => ({
  path: `weapons.${key}`,
}));

const attributePaths = ['str', 'con', 'siz', 'dex', 'int', 'pow', 'app'].map((key) => ({
  path: `attributes.${key}`,
}));

const pieces: readonly PresetPiece[] = [
  {
    kind: 'textFields',
    key: 'identity',
    fields: [
      { path: 'identity.playerName' },
      { path: 'identity.origin' },
      { path: 'identity.age' },
    ],
  },
  {
    kind: 'statPills',
    key: 'derived',
    pills: [
      { path: 'derived.hitPoints' },
      { path: 'derived.magicPoints' },
      { path: 'derived.sanity' },
    ],
  },
  { kind: 'damageBonus', key: 'damageBonus', strength: 'attributes.str', size: 'attributes.siz' },
  {
    kind: 'fields',
    key: 'attributes',
    title: 'preset.horror.attributes',
    fields: attributePaths,
  },
  { kind: 'percentSkills', key: 'skills', section: 'skills', skills: skillPaths },
  { kind: 'weapons', key: 'weapons', section: 'weapons', weapons: weaponPaths },
  {
    kind: 'textFields',
    key: 'gear',
    fields: [{ path: 'gear.equipment' }, { path: 'gear.notes' }],
  },
  { kind: 'textFields', key: 'sanity', fields: [{ path: 'sanity.notes' }] },
];

export const horrorConfig: PresetConfig = {
  templateId: 'horror_v1',
  header: { name: 'identity.characterName', subtitle: 'identity.concept' },
  pieces,
  layout: [
    { sections: ['identity', 'derived', 'damageBonus'] },
    { columns: [['attributes'], ['skills']] },
    { sections: ['weapons', 'gear', 'sanity'] },
  ],
  narrowLayout: [
    { sections: ['identity', 'derived', 'damageBonus', 'attributes', 'skills'] },
    { sections: ['weapons', 'gear', 'sanity'] },
  ],
  sectionNav: {
    after: 'derived',
    targets: [
      { label: 'sheet.play.skills', sections: ['skills'] },
      { label: 'preset.horror.weapons', sections: ['weapons'] },
    ],
  },
};
