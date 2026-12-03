export interface FantasyTemplateOptions {
  readonly derivedLeaves?: number;
}

function derivedLeaves(count: number): Record<string, unknown> {
  return Object.fromEntries(
    Array.from({ length: count }, (_, index) => [
      `derived${index + 1}`,
      {
        schema: {
          type: 'number',
          label: `Derived ${index + 1}`,
          formula: `identity_level + ${index + 1}`,
          depends_on: [['identity', 'level']],
          is_editable: false,
          default: 0,
        },
      },
    ]),
  );
}

function text(label: string, maxLength?: number): Record<string, unknown> {
  return {
    schema: {
      type: 'text',
      label,
      is_editable: true,
      default: 0,
      ...(maxLength === undefined ? {} : { max_length: maxLength }),
    },
  };
}

function number(label: string, defaultValue: number): Record<string, unknown> {
  return {
    schema: { type: 'number', label, is_editable: true, default: defaultValue },
  };
}

export function fantasyTemplate(options: FantasyTemplateOptions = {}): Record<string, unknown> {
  const derived = derivedLeaves(options.derivedLeaves ?? 1);
  return {
    id: 'fantasy_v1',
    name: 'Fantasy Template',
    license: 'cc-by-4.0',
    kinds: ['character', 'npc', 'enemy'],
    default: true,
    fields: {
      identity: {
        label: 'Identity',
        children: {
          characterName: text('Character name', 60),
          level: number('Level', 1),
        },
        order: ['characterName', 'level'],
      },
      stats: {
        label: 'Stats',
        children: { strength: number('Strength', 10) },
        order: ['strength'],
      },
      modifiers: {
        label: 'Modifiers',
        children: {
          choiceNone: {
            schema: {
              type: 'number',
              label: 'Armor',
              is_editable: true,
              default: 10,
              exclusive_group: 'armorClassAbility',
              option_label: 'None',
            },
          },
          choiceShield: {
            schema: {
              type: 'number',
              label: 'Armor',
              is_editable: true,
              default: 2,
              exclusive_group: 'armorClassAbility',
              option_label: 'Shield',
            },
          },
        },
        order: ['choiceNone', 'choiceShield'],
      },
      saves: {
        label: 'Saves',
        children: {
          strength: number('Strength save', 0),
          dexterity: number('Dexterity save', 0),
          constitution: number('Constitution save', 0),
          intelligence: number('Intelligence save', 0),
          wisdom: number('Wisdom save', 0),
          charisma: number('Charisma save', 0),
        },
        order: ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'],
      },
      skills: {
        label: 'Skills',
        children: {
          stealth: number('Stealth', 0),
          perception: number('Perception', 0),
          athletics: number('Athletics', 0),
        },
        order: ['stealth', 'perception', 'athletics'],
      },
      combat: {
        label: 'Combat',
        children: {
          hitPoints: number('Hit points', 10),
          hitPointsMax: number('Hit points max', 10),
          initiative: number('Initiative', 0),
          speed: number('Speed', 30),
        },
        order: ['hitPoints', 'hitPointsMax', 'initiative', 'speed'],
      },
      attacks: {
        label: 'Attacks',
        children: {
          list: {
            list: {
              label: 'Attack',
              columns: ['name', 'bonus'],
              capacity: 5,
              dice: '1d20 + @.bonus',
              shape: {
                name: text('Name'),
                bonus: number('Bonus', 0),
              },
            },
          },
        },
        order: ['list'],
      },
      spells: {
        label: 'Spells',
        children: {
          saveDC: number('Spell save DC', 10),
          attackBonus: number('Spell attack bonus', 0),
          atWill: text('At will'),
        },
        order: ['saveDC', 'attackBonus', 'atWill'],
      },
      derived: {
        label: 'Derived',
        children: derived,
        order: Object.keys(derived),
      },
      rules: {
        label: 'Rules',
        children: { notes: text('Notes') },
        order: ['notes'],
      },
      config: {
        label: 'Config',
        children: {
          acUsesDex: {
            schema: {
              type: 'bool',
              label: 'Armor uses DEX',
              is_editable: true,
              default: 1,
              flag: true,
            },
          },
          saveStrengthProf: {
            schema: {
              type: 'bool',
              label: 'Strength save proficiency',
              is_editable: true,
              default: 0,
              flag: true,
            },
          },
          skillStealthProf: {
            schema: {
              type: 'bool',
              label: 'Stealth proficiency',
              is_editable: true,
              default: 0,
              flag: true,
            },
          },
        },
        order: ['acUsesDex', 'saveStrengthProf', 'skillStealthProf'],
      },
    },
    dice: {
      section: { identity: '1d20 + identity_level' },
      row: {},
    },
    actions: [
      {
        id: 'long_rest',
        label: 'Long rest',
        assignments: [{ target: 'identity_level', expression: 'identity_level min 1' }],
      },
    ],
  };
}

export const TEMPLATE_CAPTURE_PROVENANCE = 'generated by src/test/template_fixture.ts';

function labelOf(key: string): string {
  const spaced = key.replace(/([a-z0-9])([A-Z])/g, '$1 $2');
  return spaced.charAt(0).toUpperCase() + spaced.slice(1);
}

function leafForValue(key: string, value: unknown): Record<string, unknown> | undefined {
  if (typeof value === 'boolean') {
    return {
      schema: {
        type: 'bool',
        label: labelOf(key),
        is_editable: true,
        default: value ? 1 : 0,
        flag: true,
      },
    };
  }
  if (typeof value === 'number') {
    return { schema: { type: 'number', label: labelOf(key), is_editable: true, default: value } };
  }
  if (typeof value === 'string') {
    return text(labelOf(key));
  }
  return undefined;
}

function groupForValue(
  key: string,
  value: Record<string, unknown>,
): Record<string, unknown> | undefined {
  const children: Record<string, unknown> = {};
  for (const [childKey, child] of Object.entries(value)) {
    if (typeof child === 'object' && child !== null && !Array.isArray(child)) {
      const nested = groupForValue(childKey, child as Record<string, unknown>);
      if (nested !== undefined) {
        children[childKey] = nested;
      }
      continue;
    }
    const leaf = leafForValue(childKey, child);
    if (leaf !== undefined) {
      children[childKey] = leaf;
    }
  }
  if (Object.keys(children).length === 0) {
    return undefined;
  }
  return { label: labelOf(key), children, order: Object.keys(children) };
}

export function templateFromSheetData(
  data: Readonly<Record<string, unknown>>,
  options: FantasyTemplateOptions = {},
): Record<string, unknown> {
  const fields: Record<string, unknown> = {};
  for (const [section, value] of Object.entries(data)) {
    if (typeof value !== 'object' || value === null || Array.isArray(value)) {
      continue;
    }
    const group = groupForValue(section, value as Record<string, unknown>);
    if (group !== undefined) {
      fields[section] = group;
    }
  }
  const derived = {
    ...derivedLeaves(options.derivedLeaves ?? 12),
    ...(fields['derived'] === undefined
      ? {}
      : (fields['derived'] as { children: object }).children),
  };
  fields['derived'] = {
    label: 'Derived',
    children: derived,
    order: Object.keys(derived),
  };
  return {
    id: 'fantasy_v1',
    name: 'Fantasy Template',
    license: 'cc-by-4.0',
    kinds: ['character', 'npc', 'enemy'],
    default: true,
    fields,
  };
}
