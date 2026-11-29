const encoder = new TextEncoder();

export const PASSWORD_MIN_BYTES = 8;
export const PASSWORD_MAX_BYTES = 72;

export type PasswordProblem = 'short' | 'long';

export function passwordBytes(value: string): number {
  return encoder.encode(value).length;
}

export function passwordProblem(value: string): PasswordProblem | undefined {
  const bytes = passwordBytes(value);

  if (bytes < PASSWORD_MIN_BYTES) {
    return 'short';
  }

  if (bytes > PASSWORD_MAX_BYTES) {
    return 'long';
  }

  return undefined;
}
