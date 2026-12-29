import { describe, expect, it } from 'vitest';
import { challengeRatingText } from '../sheet/preset/compose/challenge_rating';

describe('challenge rating text', () => {
  it.each([
    [0.125, '1/8'],
    [0.25, '1/4'],
    [0.5, '1/2'],
  ])('Happy path: the fraction %s reads %s', (value, text) => {
    expect(challengeRatingText(value)).toBe(text);
  });

  it.each([
    [0, '0'],
    [1, '1'],
    [30, '30'],
  ])('Edge: the whole number %s reads %s', (value, text) => {
    expect(challengeRatingText(value)).toBe(text);
  });

  it('Edge: a value that is no known fraction is shown as it is', () => {
    expect(challengeRatingText(0.3)).toBe('0.3');
    expect(challengeRatingText(0.124)).toBe('0.124');
  });
});
