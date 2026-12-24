import { drift, isPlainObject, requireString } from '../parse';

export interface AccountProfile {
  readonly username: string;
}

export function parseAccountProfile(data: unknown): AccountProfile {
  if (!isPlainObject(data)) {
    throw drift('account payload is not an object');
  }
  return { username: requireString(data, 'username') };
}
