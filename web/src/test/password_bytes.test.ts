import { describe, expect, it } from 'vitest';
import {
  PASSWORD_MAX_BYTES,
  PASSWORD_MIN_BYTES,
  passwordBytes,
  passwordProblem,
} from '../auth/password';

const EIGHT_BYTES = String.fromCharCode(97, 98, 99, 100, 101, 102, 103, 104);

describe('password byte limit (LGN-536)', () => {
  it('Happy path: ASCII counts one byte per character', () => {
    expect(passwordBytes(EIGHT_BYTES)).toBe(8);
    expect(passwordProblem(EIGHT_BYTES)).toBeUndefined();
  });

  it('Happy path: an accented letter counts two bytes and an emoji four', () => {
    expect(passwordBytes('\u00e1')).toBe(2);
    expect(passwordBytes('\u{1F600}')).toBe(4);
  });

  it('Edge: 36 accented letters are exactly the 72-byte limit and pass', () => {
    expect(passwordBytes('\u00e1'.repeat(36))).toBe(PASSWORD_MAX_BYTES);
    expect(passwordProblem('\u00e1'.repeat(36))).toBeUndefined();
  });

  it('Error: 37 accented letters pass 72 bytes and are refused', () => {
    expect(passwordBytes('\u00e1'.repeat(37))).toBe(74);
    expect(passwordProblem('\u00e1'.repeat(37))).toBe('long');
  });

  it('Edge: 18 emoji are 72 bytes and pass; 19 are refused', () => {
    expect(passwordBytes('\u{1F600}'.repeat(18))).toBe(72);
    expect(passwordProblem('\u{1F600}'.repeat(18))).toBeUndefined();
    expect(passwordProblem('\u{1F600}'.repeat(19))).toBe('long');
  });

  it('Edge: 8 ASCII bytes pass and 7 are short', () => {
    expect(PASSWORD_MIN_BYTES).toBe(8);
    expect(passwordProblem('12345678')).toBeUndefined();
    expect(passwordProblem('1234567')).toBe('short');
  });

  it('Edge: an empty password is short, not long', () => {
    expect(passwordProblem('')).toBe('short');
  });
});
