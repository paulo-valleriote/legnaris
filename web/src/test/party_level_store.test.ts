import { describe, expect, it } from 'vitest';
import {
  DEFAULT_PARTY_LEVEL,
  PARTY_LEVEL_STORAGE_KEY,
  clearPartyLevel,
  readPartyLevel,
  writePartyLevel,
  type PartyLevelStorage,
} from '../generate/party_level_store';

function memoryStorage(
  initial?: string,
): PartyLevelStorage & { readonly value: () => string | null } {
  let value = initial ?? null;
  return {
    getItem: () => value,
    setItem: (_key, next) => {
      value = next;
    },
    removeItem: () => {
      value = null;
    },
    value: () => value,
  };
}

describe('the remembered party level', () => {
  it('Happy path: no stored value means level 1', () => {
    expect(readPartyLevel(memoryStorage())).toBe(DEFAULT_PARTY_LEVEL);
    expect(readPartyLevel(undefined)).toBe(DEFAULT_PARTY_LEVEL);
  });

  it('Happy path: a stored level in range is read back', () => {
    expect(readPartyLevel(memoryStorage('7'))).toBe(7);
    expect(readPartyLevel(memoryStorage('20'))).toBe(20);
  });

  it('Edge: a stored level out of range or not an integer falls back to 1', () => {
    for (const raw of ['0', '21', '-3', '1.5', 'abc', '']) {
      expect(readPartyLevel(memoryStorage(raw))).toBe(DEFAULT_PARTY_LEVEL);
    }
  });

  it('Edge: an unavailable storage falls back to 1 and ignores the write', () => {
    const broken: PartyLevelStorage = {
      getItem: () => {
        throw new Error('denied');
      },
      setItem: () => {
        throw new Error('denied');
      },
    };

    expect(readPartyLevel(broken)).toBe(DEFAULT_PARTY_LEVEL);
    expect(() => writePartyLevel(broken, 9)).not.toThrow();
    expect(() => writePartyLevel(undefined, 9)).not.toThrow();
  });

  it('Happy path: clearing removes the stored level', () => {
    const storage = memoryStorage();

    writePartyLevel(storage, 9);
    clearPartyLevel(storage);

    expect(storage.value()).toBeNull();
    expect(readPartyLevel(storage)).toBe(DEFAULT_PARTY_LEVEL);
  });

  it('Happy path: writing keeps the chosen level under the shared key', () => {
    const storage = memoryStorage();

    writePartyLevel(storage, 12);

    expect(storage.value()).toBe('12');
    expect(readPartyLevel(storage)).toBe(12);
    expect(PARTY_LEVEL_STORAGE_KEY).toBe('lg.generate.partyLevel');
  });
});
