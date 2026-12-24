const ABILITIES = ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'];
const SAVE_FLAGS = ABILITIES.map((ability) => `save${ability.charAt(0).toUpperCase()}${ability.slice(1)}`);
const DC_BASE = 8;
const NOTES_DC = /(?<!\bescape\s*\(?\s*)\bDC\s*([0-9]+)\b/gi;

function isObject(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function records(value) {
  if (!isObject(value)) {
    return [];
  }
  const items = isObject(value.list) ? Object.values(value.list) : Object.values(value);
  return items.filter(isObject);
}

function recordCount(value) {
  if (!isObject(value)) {
    return 0;
  }
  if (isObject(value.list)) {
    return Object.keys(value.list).length;
  }
  return Object.keys(value).length;
}

module.exports = (output, context) => {
  let sheet;
  try {
    sheet = JSON.parse(output);
  } catch (err) {
    return { pass: false, score: 0, reason: 'stat block is not valid JSON' };
  }
  if (!isObject(sheet)) {
    return { pass: false, score: 0, reason: 'stat block is not an object' };
  }

  const identity = sheet.identity;
  if (!isObject(identity)) {
    return { pass: false, score: 0, reason: 'identity is missing' };
  }

  const expected = isObject(context?.test?.metadata?.expected) ? context.test.metadata.expected : {};
  const problems = [];
  if (typeof identity.name !== 'string' || identity.name.trim().length < 2) {
    problems.push('name is empty');
  }
  const challengeRating = identity.challengeRating;
  if (typeof challengeRating !== 'number' || !Number.isFinite(challengeRating) || challengeRating < 0 || challengeRating > 30) {
    problems.push(`challenge rating ${JSON.stringify(challengeRating)} is outside 0..30`);
  } else if (typeof expected.challengeRating === 'number') {
    if (challengeRating !== expected.challengeRating) {
      problems.push(`challenge rating ${challengeRating} should be ${expected.challengeRating}`);
    }
  } else if (typeof expected.challengeRatingMin === 'number' && typeof expected.challengeRatingMax === 'number') {
    if (challengeRating < expected.challengeRatingMin || challengeRating > expected.challengeRatingMax) {
      problems.push(`challenge rating ${challengeRating} should be between ${expected.challengeRatingMin} and ${expected.challengeRatingMax}`);
    }
  }

  const abilities = sheet.abilities;
  if (!isObject(abilities)) {
    problems.push('abilities are missing');
  } else {
    for (const ability of ABILITIES) {
      const group = abilities[ability];
      if (!isObject(group)) {
        problems.push(`${ability} is missing`);
        continue;
      }
      const score = group.score;
      if (!Number.isInteger(score) || score < 1 || score > 30) {
        problems.push(`${ability} score ${JSON.stringify(score)} is outside 1..30`);
        continue;
      }
      const expectedMod = Math.floor((score - 10) / 2);
      if (group.mod !== expectedMod) {
        problems.push(`${ability} modifier ${group.mod} should be ${expectedMod}`);
      }
    }
  }

  const saves = sheet.saves;
  if (!isObject(saves)) {
    problems.push('saves are missing');
  } else {
    for (const ability of ABILITIES) {
      const group = saves[ability];
      if (!isObject(group) || typeof group.total !== 'number' || !Number.isFinite(group.total)) {
        problems.push(`${ability} save is missing its total`);
      }
    }
  }

  const hitPoints = sheet.hitPoints;
  if (!isObject(hitPoints) || typeof hitPoints.maximum !== 'number' || !Number.isFinite(hitPoints.maximum) || hitPoints.maximum < 1) {
    problems.push('hitPoints.maximum is not a positive number');
  }

  const armorClass = isObject(sheet.armor) ? sheet.armor.armorClass : undefined;
  if (typeof armorClass !== 'number' || !Number.isFinite(armorClass) || armorClass < 1) {
    problems.push('armor.armorClass is not a positive number');
  }

  const proficiency = isObject(identity) ? identity.proficiencyBonus : undefined;
  let withSave = 0;
  for (const action of records(sheet.actions)) {
    const name = typeof action.name === 'string' ? action.name : '(unnamed)';
    const saves = SAVE_FLAGS.filter((flag) => action[flag] === 1);
    const flagged = SAVE_FLAGS.filter((flag) => action[flag] !== 0 && action[flag] !== undefined && action[flag] !== 1);
    if (flagged.length > 0) {
      problems.push(`${name}: save flag ${flagged[0]} must be 0 or 1`);
    }
    if (saves.length > 1) {
      problems.push(`${name}: ${saves.length} save abilities should be at most 1`);
    }
    if (saves.length === 1) {
      withSave += 1;
    }
    let expectedDC = 0;
    if (saves.length === 1 && isObject(abilities)) {
      let modifier = 0;
      for (const ability of ABILITIES) {
        if (action[`ability${ability.charAt(0).toUpperCase()}${ability.slice(1)}`] === 1 && isObject(abilities[ability])) {
          modifier += abilities[ability].mod;
        }
      }
      const misc = typeof action.saveMisc === 'number' ? action.saveMisc : 0;
      expectedDC = DC_BASE + (typeof proficiency === 'number' ? proficiency : 0) + modifier + misc;
    }
    if (action.saveDC !== expectedDC) {
      problems.push(`${name}: save DC ${JSON.stringify(action.saveDC)} should be ${expectedDC}`);
    }
    if (typeof action.notes === 'string') {
      for (const match of action.notes.matchAll(NOTES_DC)) {
        if (Number(match[1]) !== expectedDC) {
          problems.push(`${name}: DC ${match[1]} in notes should be ${expectedDC}`);
        }
      }
    }
  }
  if (expected.requiresActionSave === true && withSave === 0) {
    problems.push('at least one action must force a save');
  }

  const traits = recordCount(sheet.traits);
  const actions = recordCount(sheet.actions);
  if (traits === 0 && actions === 0) {
    problems.push('at least one trait or action is required');
  }

  if (problems.length > 0) {
    return { pass: false, score: 0, reason: problems.join('; ') };
  }
  return { pass: true, score: 1, reason: 'stat block is coherent' };
};
