import { describe, expect, it } from 'vitest';
import { conceptExcerpt, relativeAge } from '../generate/pending_copy';

const MINUTE = 60_000;
const NOW = Date.parse('2026-12-23T12:00:00Z');

describe('pending generation excerpt (LGN-675)', () => {
  it('Happy path: a short concept is shown whole', () => {
    expect(conceptExcerpt('A calm human cleric who keeps the lamps')).toBe(
      'A calm human cleric who keeps the lamps',
    );
  });

  it('Edge: a missing, blank or whitespace-only concept has no excerpt', () => {
    expect(conceptExcerpt(undefined)).toBeUndefined();
    expect(conceptExcerpt('')).toBeUndefined();
    expect(conceptExcerpt(' \n\t ')).toBeUndefined();
  });

  it('Edge: a long concept is cut at a word boundary within 60 characters and marked', () => {
    const concept = `${'ranger '.repeat(20)}end`;
    const excerpt = conceptExcerpt(concept) ?? '';

    expect(excerpt.endsWith('\u2026')).toBe(true);
    expect(Array.from(excerpt.slice(0, -1)).length).toBeLessThanOrEqual(60);
    expect(excerpt.slice(0, -1).endsWith('ranger')).toBe(true);
  });

  it('Edge: a long emoji concept is cut by code points, never inside a surrogate pair', () => {
    const concept = '\u{1F9D9}'.repeat(80);
    const excerpt = conceptExcerpt(concept) ?? '';

    expect(excerpt).toBe(`${'\u{1F9D9}'.repeat(60)}\u2026`);
  });

  it('Edge: a long concept without spaces is cut at 60 code points', () => {
    const excerpt = conceptExcerpt('x'.repeat(100)) ?? '';

    expect(excerpt).toBe(`${'x'.repeat(60)}\u2026`);
  });

  it('Edge: a concept of exactly 60 code points is not marked as cut', () => {
    const concept = 'a'.repeat(60);

    expect(conceptExcerpt(concept)).toBe(concept);
  });
});

describe('pending generation age (LGN-675)', () => {
  it('Edge: a missing finish time omits the ready part', () => {
    expect(relativeAge(undefined, NOW)).toBeUndefined();
  });

  it('Edge: an invalid finish time omits the ready part', () => {
    expect(relativeAge(new Date(Number.NaN), NOW)).toBeUndefined();
  });

  it('Edge: a finish time in the future omits the ready part', () => {
    expect(relativeAge(new Date(NOW + MINUTE), NOW)).toBeUndefined();
  });

  it('Happy path: the age reads just now, minutes, hours and days', () => {
    expect(relativeAge(new Date(NOW), NOW)).toBe('just now');
    expect(relativeAge(new Date(NOW - 3 * MINUTE), NOW)).toBe('3 min ago');
    expect(relativeAge(new Date(NOW - 5 * 60 * MINUTE), NOW)).toBe('5 h ago');
    expect(relativeAge(new Date(NOW - 3 * 24 * 60 * MINUTE), NOW)).toBe('3 d ago');
  });
});
