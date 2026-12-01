module.exports = (output) => {
  let sheet;
  try {
    sheet = JSON.parse(output);
  } catch (err) {
    return { pass: false, score: 0, reason: 'stat block is not valid JSON' };
  }
  if (sheet === null || typeof sheet !== 'object' || Array.isArray(sheet)) {
    return { pass: false, score: 0, reason: 'stat block is not an object' };
  }

  const identity = sheet.identity;
  if (identity === null || typeof identity !== 'object' || Array.isArray(identity)) {
    return { pass: false, score: 0, reason: 'identity is missing' };
  }

  const problems = [];
  if (typeof identity.name !== 'string' || identity.name.trim().length < 2) {
    problems.push('name is empty');
  }
  const challengeRating = identity.challengeRating;
  if (typeof challengeRating !== 'number' || !Number.isFinite(challengeRating) || challengeRating < 0 || challengeRating > 30) {
    problems.push(`challenge rating ${JSON.stringify(challengeRating)} is outside 0..30`);
  }

  if (problems.length > 0) {
    return { pass: false, score: 0, reason: problems.join('; ') };
  }
  return { pass: true, score: 1, reason: 'stat block is coherent' };
};
