import type { MessageKey } from '../../../../l10n/strings';
import type { PresetConfig, PresetPiece } from '../types';

const abilityScores = [
  {
    score: 'abilities.strength.score',
    modifier: 'abilities.strength.mod',
    row: 'abilities.strength',
  },
  {
    score: 'abilities.dexterity.score',
    modifier: 'abilities.dexterity.mod',
    row: 'abilities.dexterity',
  },
  {
    score: 'abilities.constitution.score',
    modifier: 'abilities.constitution.mod',
    row: 'abilities.constitution',
  },
  {
    score: 'abilities.intelligence.score',
    modifier: 'abilities.intelligence.mod',
    row: 'abilities.intelligence',
  },
  { score: 'abilities.wisdom.score', modifier: 'abilities.wisdom.mod', row: 'abilities.wisdom' },
  {
    score: 'abilities.charisma.score',
    modifier: 'abilities.charisma.mod',
    row: 'abilities.charisma',
  },
];

const savingThrows = [
  { proficiency: 'saves.strength.prof', total: 'saves.strength.total', row: 'saves.strength' },
  { proficiency: 'saves.dexterity.prof', total: 'saves.dexterity.total', row: 'saves.dexterity' },
  {
    proficiency: 'saves.constitution.prof',
    total: 'saves.constitution.total',
    row: 'saves.constitution',
  },
  {
    proficiency: 'saves.intelligence.prof',
    total: 'saves.intelligence.total',
    row: 'saves.intelligence',
  },
  { proficiency: 'saves.wisdom.prof', total: 'saves.wisdom.total', row: 'saves.wisdom' },
  { proficiency: 'saves.charisma.prof', total: 'saves.charisma.total', row: 'saves.charisma' },
];

const skills = [
  {
    rank: 'skills.acrobatics.rank',
    total: 'skills.acrobatics.total',
    row: 'skills.acrobatics',
    ability: 'DEX',
  },
  {
    rank: 'skills.animalHandling.rank',
    total: 'skills.animalHandling.total',
    row: 'skills.animalHandling',
    ability: 'WIS',
  },
  {
    rank: 'skills.arcana.rank',
    total: 'skills.arcana.total',
    row: 'skills.arcana',
    ability: 'INT',
  },
  {
    rank: 'skills.athletics.rank',
    total: 'skills.athletics.total',
    row: 'skills.athletics',
    ability: 'STR',
  },
  {
    rank: 'skills.deception.rank',
    total: 'skills.deception.total',
    row: 'skills.deception',
    ability: 'CHA',
  },
  {
    rank: 'skills.history.rank',
    total: 'skills.history.total',
    row: 'skills.history',
    ability: 'INT',
  },
  {
    rank: 'skills.insight.rank',
    total: 'skills.insight.total',
    row: 'skills.insight',
    ability: 'WIS',
  },
  {
    rank: 'skills.intimidation.rank',
    total: 'skills.intimidation.total',
    row: 'skills.intimidation',
    ability: 'CHA',
  },
  {
    rank: 'skills.investigation.rank',
    total: 'skills.investigation.total',
    row: 'skills.investigation',
    ability: 'INT',
  },
  {
    rank: 'skills.medicine.rank',
    total: 'skills.medicine.total',
    row: 'skills.medicine',
    ability: 'WIS',
  },
  {
    rank: 'skills.nature.rank',
    total: 'skills.nature.total',
    row: 'skills.nature',
    ability: 'INT',
  },
  {
    rank: 'skills.perception.rank',
    total: 'skills.perception.total',
    row: 'skills.perception',
    ability: 'WIS',
  },
  {
    rank: 'skills.performance.rank',
    total: 'skills.performance.total',
    row: 'skills.performance',
    ability: 'CHA',
  },
  {
    rank: 'skills.persuasion.rank',
    total: 'skills.persuasion.total',
    row: 'skills.persuasion',
    ability: 'CHA',
  },
  {
    rank: 'skills.religion.rank',
    total: 'skills.religion.total',
    row: 'skills.religion',
    ability: 'INT',
  },
  {
    rank: 'skills.sleightOfHand.rank',
    total: 'skills.sleightOfHand.total',
    row: 'skills.sleightOfHand',
    ability: 'DEX',
  },
  {
    rank: 'skills.stealth.rank',
    total: 'skills.stealth.total',
    row: 'skills.stealth',
    ability: 'DEX',
  },
  {
    rank: 'skills.survival.rank',
    total: 'skills.survival.total',
    row: 'skills.survival',
    ability: 'WIS',
  },
];

const conditionPaths = [
  'status.conditions.blinded',
  'status.conditions.charmed',
  'status.conditions.deafened',
  'status.conditions.frightened',
  'status.conditions.grappled',
  'status.conditions.incapacitated',
  'status.conditions.invisible',
  'status.conditions.paralyzed',
  'status.conditions.petrified',
  'status.conditions.poisoned',
  'status.conditions.prone',
  'status.conditions.restrained',
  'status.conditions.stunned',
  'status.conditions.unconscious',
];

const hitDicePieces: PresetPiece[] = ['d6', 'd8', 'd10', 'd12'].map((die) => ({
  kind: 'pips',
  key: `hitDice${die.toUpperCase()}`,
  count: `hitDice.${die}.spent`,
  max: `hitDice.${die}.extra`,
}));

const paths = (...list: string[]) => list.map((path) => ({ path }));
const grouped = (group: MessageKey, ...list: string[]) => list.map((path) => ({ path, group }));

const abilityKeys = ['Strength', 'Dexterity', 'Constitution', 'Intelligence', 'Wisdom', 'Charisma'];

const setupPieces: readonly PresetPiece[] = [
  {
    kind: 'fields',
    key: 'armorSetup',
    openWide: true,
    title: 'preset.fields.armor',
    summary: 'armor.armorClass',
    fields: [
      ...paths(
        'armor.choiceNone',
        'armor.choiceLight',
        'armor.choiceMedium',
        'armor.choiceHeavy',
        'armor.choiceBarbarian',
        'armor.choiceMonk',
      ),
      {
        path: 'armor.base',
        showWhen: ['armor.choiceLight', 'armor.choiceMedium', 'armor.choiceHeavy'],
      },
      ...paths('armor.shield', 'armor.misc'),
    ],
  },
  {
    kind: 'fields',
    key: 'movementSetup',
    openWide: true,
    title: 'preset.fields.movement',
    fields: paths(
      'combat.initiative.alert',
      'combat.initiative.misc',
      'combat.speed.base',
      'combat.armorStrengthRequirement',
    ),
  },
  {
    kind: 'fields',
    key: 'hitPointsSetup',
    openWide: true,
    title: 'preset.fields.hitPoints',
    summary: 'combat.hp.max',
    fields: paths(
      'combat.hp.base',
      'combat.hp.perLevel',
      'combat.hp.misc',
      'hitDice.primary.size',
      'hitDice.d6.extra',
      'hitDice.d8.extra',
      'hitDice.d10.extra',
      'hitDice.d12.extra',
    ),
  },
  {
    kind: 'fields',
    key: 'savesSetup',
    openWide: true,
    title: 'preset.fields.saves',
    fields: savingThrows.map((save) => ({ path: `${save.row}.misc` })),
  },
  {
    kind: 'fields',
    key: 'skillsSetup',
    title: 'preset.fields.skills',
    summary: 'passive.perception',
    fields: [
      ...skills.map((skill) => ({ path: `${skill.row}.misc` })),
      ...paths('passive.choiceNone', 'passive.choiceAdvantage', 'passive.choiceDisadvantage'),
    ],
  },
  {
    kind: 'fields',
    key: 'spellcastingSetup',
    title: 'preset.fields.spellcasting',
    summary: 'spellcasting.saveDC',
    fields: paths(
      ...abilityKeys.map((ability) => `spellcasting.ability${ability}`),
      'spellcasting.abilityMod',
      'spellcasting.attack',
      'spellcasting.saveDC',
      'spellcasting.preparedLimit',
      ...[1, 2, 3, 4, 5, 6, 7, 8, 9].map((level) => `spellcasting.slot${level}.total`),
      'spellcasting.pact.count',
      'spellcasting.pact.level',
    ),
  },
  {
    kind: 'fields',
    key: 'coins',
    title: 'preset.fields.coins',
    open: true,
    fields: paths(
      'coins.cp',
      'coins.sp',
      'coins.ep',
      'coins.gp',
      'coins.pp',
      'inventory.totalWeight',
      'combat.carryingCapacity',
      'inventory.attuned',
    ),
  },
  { kind: 'diceFormulas', key: 'diceFormulas' },
];

const pieces: readonly PresetPiece[] = [
  {
    kind: 'fields',
    key: 'identity',
    title: 'preset.fields.character',
    openWide: true,
    fields: [
      ...grouped(
        'preset.fields.origin',
        'identity.species',
        'identity.background',
        'identity.subclass',
        'identity.size',
        'identity.creatureType',
      ),
      ...grouped('preset.fields.proficiencies', 'identity.languages', 'identity.tools'),
      { path: 'identity.training', multiline: true, group: 'preset.fields.proficiencies' },
      { path: 'identity.pendingChoices', multiline: true, group: 'preset.fields.notes' },
      { path: 'identity.conceptNotes', multiline: true, group: 'preset.fields.notes' },
    ],
  },
  {
    kind: 'fields',
    key: 'progress',
    title: 'preset.fields.progress',
    bare: true,
    fields: paths('identity.level', 'status.heroicInspiration', 'identity.jackOfAllTrades'),
  },
  {
    kind: 'statPills',
    key: 'vitals',
    pills: [
      { path: 'armor.armorClass' },
      { path: 'combat.initiative.total', row: 'combat.initiative' },
      { path: 'combat.speed.total', row: 'combat.speed' },
      { path: 'identity.proficiencyBonus' },
      { path: 'passive.perception' },
    ],
  },
  {
    kind: 'hitPoints',
    key: 'hitPoints',
    current: 'combat.hp.current',
    max: 'combat.hp.max',
    temp: 'combat.hp.temp',
    downNotice: 'preset.hitPoints.downSaves',
  },
  {
    kind: 'abilityGrid',
    key: 'abilities',
    section: 'abilities',
    abilities: abilityScores,
    grouped: true,
  },
  { kind: 'saveList', key: 'saves', section: 'saves', saves: savingThrows },
  { kind: 'skillList', key: 'skills', section: 'skills', max: 2, skills },
  {
    kind: 'conditionsSummary',
    key: 'conditionsSummary',
    conditions: conditionPaths.map((path) => ({ path })),
  },
  {
    kind: 'conditions',
    key: 'conditions',
    conditions: conditionPaths.map((path) => ({ path })),
    exhaustion: { level: 'exhaustion.level', max: 6, penalty: 'exhaustion.penalty' },
  },
  {
    kind: 'pips',
    key: 'deathSavesSuccesses',
    count: 'status.deathSaves.successes',
    max: 3,
    heading: 'preset.deathSaves.title',
    label: 'preset.deathSaves.successes',
    critical: true,
  },
  {
    kind: 'pips',
    key: 'deathSavesFailures',
    count: 'status.deathSaves.failures',
    max: 3,
    label: 'preset.deathSaves.failures',
    critical: true,
  },
  {
    kind: 'pips',
    key: 'hitDicePrimary',
    count: 'hitDice.primary.spent',
    max: 'hitDice.primary.count',
  },
  ...hitDicePieces,
  {
    kind: 'spellSlots',
    key: 'spellSlots',
    levels: [1, 2, 3, 4, 5, 6, 7, 8, 9].map((level) => ({
      level,
      count: `spellcasting.slot${level}.spent`,
      max: `spellcasting.slot${level}.total`,
    })),
    pact: { count: 'spellcasting.pact.used', max: 'spellcasting.pact.count' },
  },
  {
    kind: 'recordTable',
    key: 'attacks',
    list: 'attacks.list',
    columns: [
      'name',
      'toHit',
      'damageBonus',
      'damage',
      'notes',
      'attackAbility',
      'misc',
      'proficient',
    ],
    tracks: [
      'minmax(8rem, 1.4fr)',
      '4.5rem',
      '7.5rem',
      '6rem',
      'minmax(8rem, 2fr)',
      '7.5rem',
      '4.5rem',
      '5.5rem',
    ],
    slots: [1, 5, 7, 6, 8, 2, 4, 3],
    nameColumn: 'name',
    rollColumn: 'toHit',
    damageColumn: 'damage',
  },
  { kind: 'recordTable', key: 'inventory', list: 'inventory.items' },
  { kind: 'recordTable', key: 'features', list: 'features.list' },
  {
    kind: 'readout',
    key: 'spellcastingReadout',
    items: [
      { path: 'spellcasting.saveDC' },
      { path: 'spellcasting.attack' },
      { path: 'spellcasting.abilityMod' },
      { path: 'spellcasting.preparedLimit' },
    ],
  },
  { kind: 'recordTable', key: 'spells', list: 'spells.list', playColumns: ['prepared'] },
  {
    kind: 'recordTable',
    key: 'resources',
    list: 'resources.list',
    columns: ['name', 'max', 'used', 'resourceRecharge'],
    tracks: ['minmax(10rem, 2fr)', '5rem', '5rem', 'minmax(9rem, 1.2fr)'],
    slots: [1, 3, 2, 4],
    playColumns: ['used'],
  },
  { kind: 'resetBar', key: 'rests', actions: ['long_rest', 'short_rest'] },
  { kind: 'rollMode', key: 'rollMode' },
  { kind: 'xpBar', key: 'xp', level: 'identity.level', xp: 'status.xp' },
  ...setupPieces,
];

export const fifthCharacterConfig: PresetConfig = {
  templateId: 'fifth_character_v1',
  header: {
    name: 'identity.name',
    subtitle: 'identity.class',
    identity: {
      level: 'identity.level',
      species: 'identity.species',
      class: 'identity.class',
      subclass: 'identity.subclass',
      background: 'identity.background',
    },
    trailing: 'rollMode',
    toolbar: 'rests',
  },
  pieces,
  defaultTab: 'overview',
  fieldTabPrimaries: {
    'combat.hp.max': 'overview',
    'armor.armorClass': 'overview',
    'passive.perception': 'overview',
    'spellcasting.slot1.total': 'magic',
    'spellcasting.slot2.total': 'magic',
    'spellcasting.slot3.total': 'magic',
    'spellcasting.slot4.total': 'magic',
    'spellcasting.slot5.total': 'magic',
    'spellcasting.slot6.total': 'magic',
    'spellcasting.slot7.total': 'magic',
    'spellcasting.slot8.total': 'magic',
    'spellcasting.slot9.total': 'magic',
    'spellcasting.pact.count': 'magic',
    'hitDice.d6.extra': 'actions',
    'hitDice.d8.extra': 'actions',
    'hitDice.d10.extra': 'actions',
    'hitDice.d12.extra': 'actions',
  },
  unrenderedFields: [
    'hitDice.primary.remaining',
    'hitDice.d6.remaining',
    'hitDice.d8.remaining',
    'hitDice.d10.remaining',
    'hitDice.d12.remaining',
    'spellcasting.slot1.remaining',
    'spellcasting.slot2.remaining',
    'spellcasting.slot3.remaining',
    'spellcasting.slot4.remaining',
    'spellcasting.slot5.remaining',
    'spellcasting.slot6.remaining',
    'spellcasting.slot7.remaining',
    'spellcasting.slot8.remaining',
    'spellcasting.slot9.remaining',
    'spellcasting.pact.remaining',
  ],
  tabs: [
    {
      id: 'overview',
      label: 'sheet.tabs.overview',
      blocks: [
        { sections: ['hitPoints', 'conditionsSummary', 'vitals'], statusBoard: true },
        {
          columns: [
            ['abilities', 'saves'],
            ['skills', 'conditions'],
          ],
        },
      ],
    },
    {
      id: 'actions',
      label: 'sheet.tabs.actions',
      blocks: [
        { sections: ['attacks'] },
        { sections: ['resources'] },
        {
          columns: [
            ['deathSavesSuccesses', 'deathSavesFailures'],
            ['hitDicePrimary', 'hitDiceD6', 'hitDiceD8', 'hitDiceD10', 'hitDiceD12'],
          ],
          panel: true,
        },
      ],
    },
    {
      id: 'magic',
      label: 'sheet.tabs.magic',
      blocks: [
        { sections: ['spellcastingReadout'], panel: true },
        { sections: ['spellSlots'] },
        { sections: ['spells'] },
      ],
    },
    {
      id: 'gear',
      label: 'sheet.tabs.gear',
      blocks: [{ sections: ['coins'], panel: true }, { sections: ['inventory'] }],
    },
    {
      id: 'bio',
      label: 'sheet.tabs.bio',
      blocks: [{ sections: ['xp', 'progress'] }, { columns: [['identity'], ['features']] }],
    },
    {
      id: 'config',
      label: 'sheet.tabs.config',
      blocks: [
        {
          columns: [
            ['armorSetup', 'hitPointsSetup', 'spellcastingSetup'],
            ['movementSetup', 'savesSetup', 'skillsSetup', 'diceFormulas'],
          ],
        },
      ],
    },
  ],
};
export const fifthDemoCharacterConfig: PresetConfig = {
  ...fifthCharacterConfig,
  pieces: fifthCharacterConfig.pieces.map((piece) =>
    piece.kind === 'abilityGrid'
      ? { ...piece, grouped: undefined }
      : piece.kind === 'fields' && piece.key === 'identity'
        ? {
            ...piece,
            fields: piece.fields.filter((field) => field.path !== 'identity.pendingChoices'),
          }
        : piece,
  ),
};
