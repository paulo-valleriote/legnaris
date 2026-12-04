const ABILITIES = ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'];

function isObject(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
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
