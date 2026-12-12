export const PARTY_LEVEL_STORAGE_KEY = 'lg.generate.partyLevel';

export const MIN_PARTY_LEVEL = 1;
export const MAX_PARTY_LEVEL = 20;
export const DEFAULT_PARTY_LEVEL = 1;

export interface PartyLevelStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem?(key: string): void;
}

export function browserPartyLevelStorage(): PartyLevelStorage | undefined {
  try {
    return window.localStorage;
  } catch {
    return undefined;
  }
}

export function readPartyLevel(storage: PartyLevelStorage | undefined): number {
  if (storage === undefined) {
    return DEFAULT_PARTY_LEVEL;
  }
  let raw: string | null;
  try {
    raw = storage.getItem(PARTY_LEVEL_STORAGE_KEY);
  } catch {
    return DEFAULT_PARTY_LEVEL;
  }
  if (raw === null) {
    return DEFAULT_PARTY_LEVEL;
  }
  const level = Number(raw);
  if (!Number.isInteger(level) || level < MIN_PARTY_LEVEL || level > MAX_PARTY_LEVEL) {
    return DEFAULT_PARTY_LEVEL;
  }
  return level;
}

export function clearPartyLevel(storage: PartyLevelStorage | undefined): void {
  if (storage === undefined || typeof storage.removeItem !== 'function') {
    return;
  }
  try {
    storage.removeItem(PARTY_LEVEL_STORAGE_KEY);
  } catch {
    return;
  }
}

export function writePartyLevel(storage: PartyLevelStorage | undefined, level: number): void {
  if (storage === undefined) {
    return;
  }
  try {
    storage.setItem(PARTY_LEVEL_STORAGE_KEY, String(level));
  } catch {
    return;
  }
}
