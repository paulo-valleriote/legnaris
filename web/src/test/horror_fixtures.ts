import type { Sheet } from '../api/models/sheet';
import { parseSheet } from '../api/models/sheet';
import type { TemplateDetail } from '../api/models/template';
import { parseTemplateDetail } from '../api/models/template';

export const HORROR_TEMPLATE_ID = 'horror_v1';

export const HORROR_SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd73';

const SKILLS = [
  { key: 'brawl', label: 'Brawl', base: 25 },
  { key: 'dodge', label: 'Dodge (base DEX x2)', base: 0 },
  { key: 'firearmHandgun', label: 'Firearm (Handgun)', base: 0 },
  { key: 'firearmRifle', label: 'Firearm (Rifle)', base: 0 },
  { key: 'stealth', label: 'Stealth', base: 10 },
  { key: 'spot', label: 'Spot', base: 25 },
  { key: 'listen', label: 'Listen', base: 25 },
  { key: 'persuade', label: 'Persuade', base: 15 },
  { key: 'insight', label: 'Insight', base: 5 },
  { key: 'firstAid', label: 'First Aid', base: 30 },
  { key: 'drive', label: 'Drive', base: 20 },
  { key: 'knowledgeOccult', label: 'Knowledge (Occult)', base: 5 },
];

function number(defaultValue: number, min?: number, max?: number): Record<string, unknown> {
  return {
    schema: {
      type: 'number',
      label: 'placeholder',
      is_editable: true,
      default: defaultValue,
      ...(min === undefined ? {} : { min }),
      ...(max === undefined ? {} : { max }),
    },
  };
}

function labeledNumber(label: string, defaultValue: number, min: number, max: number) {
  const field = number(defaultValue, min, max) as {
    schema: Record<string, unknown>;
  };
  field.schema.label = label;
  return field;
}

function textField(label: string, maxLength: number): Record<string, unknown> {
  return {
    schema: { type: 'text', label, is_editable: true, default: 0, max_length: maxLength },
  };
}

function derived(label: string, formula: string, dependsOn: readonly (readonly string[])[]) {
  return {
    schema: {
      type: 'number',
      label,
      formula,
      depends_on: dependsOn,
      is_editable: false,
      default: 0,
      min: 0,
      max: 99,
    },
  };
}

function weapon(index: number): Record<string, unknown> {
  return {
    label: `Weapon ${index}`,
    children: {
      name: textField('Name', 40),
      skill: labeledNumber('Skill', 0, 0, 100),
      damage: textField('Damage', 40),
      notes: textField('Notes', 60),
    },
    order: ['name', 'skill', 'damage', 'notes'],
  };
}

export function horrorTemplatePayload(): Record<string, unknown> {
  return {
    id: HORROR_TEMPLATE_ID,
    name: 'Horror',
    license: 'orc',
    kinds: ['character', 'npc', 'enemy'],
    default: false,
    fields: {
      identity: {
        label: 'Identity',
        children: {
          characterName: textField('Character name', 60),
          playerName: textField('Player name', 40),
          concept: textField('Concept', 60),
          origin: textField('Origin', 40),
          age: labeledNumber('Age', 0, 0, 999),
        },
        order: ['characterName', 'playerName', 'concept', 'origin', 'age'],
      },
      attributes: {
        label: 'Attributes',
        children: {
          str: labeledNumber('Strength (STR)', 10, 3, 18),
          con: labeledNumber('Constitution (CON)', 10, 3, 18),
          siz: labeledNumber('Size (SIZ)', 10, 3, 18),
          dex: labeledNumber('Dexterity (DEX)', 10, 3, 18),
          int: labeledNumber('Intelligence (INT)', 10, 3, 18),
          pow: labeledNumber('Power (POW)', 10, 3, 18),
          app: labeledNumber('Appearance (APP)', 10, 3, 18),
        },
        order: ['str', 'con', 'siz', 'dex', 'int', 'pow', 'app'],
      },
      derived: {
        label: 'Derived',
        children: {
          hitPoints: derived('Hit points', 'ceil((attributes_con + attributes_siz) / 2)', [
            ['attributes', 'con'],
            ['attributes', 'siz'],
          ]),
          magicPoints: derived('Magic points', 'attributes_pow', [['attributes', 'pow']]),
          sanity: derived('Sanity', 'min(attributes_pow * 5, 99)', [['attributes', 'pow']]),
        },
        order: ['hitPoints', 'magicPoints', 'sanity'],
      },
      skills: {
        label: 'Skills',
        children: Object.fromEntries(
          SKILLS.map((skill) => [skill.key, labeledNumber(skill.label, skill.base, 0, 100)]),
        ),
        order: SKILLS.map((skill) => skill.key),
      },
      weapons: {
        label: 'Weapons',
        children: { weapon1: weapon(1), weapon2: weapon(2), weapon3: weapon(3) },
        order: ['weapon1', 'weapon2', 'weapon3'],
      },
      gear: {
        label: 'Gear',
        children: { equipment: textField('Equipment', 2000), notes: textField('Notes', 2000) },
        order: ['equipment', 'notes'],
      },
      sanity: {
        label: 'Sanity',
        children: { notes: textField('Sanity and madness notes', 2000) },
        order: ['notes'],
      },
    },
    section_order: ['identity', 'attributes', 'derived', 'skills', 'weapons', 'gear', 'sanity'],
  };
}

export function horrorTemplate(): TemplateDetail {
  return parseTemplateDetail(horrorTemplatePayload());
}

export function horrorSheetData(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    identity: {
      characterName: 'Mara the Elder',
      playerName: 'Ana',
      concept: 'Antiquarian',
      origin: 'Arkham',
      age: 61,
    },
    attributes: { str: 14, con: 12, siz: 13, dex: 11, int: 15, pow: 16, app: 10 },
    derived: { hitPoints: 13, magicPoints: 16, sanity: 80 },
    skills: Object.fromEntries(SKILLS.map((skill) => [skill.key, skill.base])),
    weapons: {
      weapon1: { name: 'Knife', skill: 25, damage: '1D4', notes: 'Close' },
      weapon2: { name: 'Revolver', skill: 0, damage: '1D10', notes: 'Firearm' },
      weapon3: { name: '', skill: 0, damage: '', notes: '' },
    },
    gear: { equipment: 'Lantern', notes: '' },
    sanity: { notes: '' },
    ...overrides,
  };
}

export function horrorSheetPayload(
  overrides: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    id: HORROR_SHEET_ID,
    template_id: HORROR_TEMPLATE_ID,
    kind: 'character',
    name: 'Mara the Elder',
    data: horrorSheetData(),
    dice: { section: {}, row: {} },
    created_at: '2026-11-30T10:00:00Z',
    updated_at: '2026-11-30T10:00:00Z',
    ...overrides,
  };
}

export function horrorSheet(): Sheet {
  return parseSheet(horrorSheetPayload());
}
