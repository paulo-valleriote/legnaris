import { drift, isPlainObject, requireNumber, requireString } from '../parse';

export const STEP_UP_PATHS = {
  issue: '/auth/step-up',
  verify: '/auth/step-up/verify',
} as const;

export const STEP_UP_HEADER = 'X-Step-Up-Token';

export type StepUpAction = 'billing_cancel' | 'billing_refund';

export interface StepUpChallenge {
  readonly challengeId: string;
  readonly expiresIn: number;
  readonly resendAfter: number;
  readonly emailMasked: string;
}

export interface StepUpGrant {
  readonly token: string;
  readonly expiresIn: number;
}

function requireFilled(source: Record<string, unknown>, key: string): string {
  const value = requireString(source, key);

  if (value === '') {
    throw drift(`required string "${key}" is empty`);
  }

  return value;
}

export function parseStepUpChallenge(data: unknown): StepUpChallenge {
  if (!isPlainObject(data)) {
    throw drift('step-up answer is not an object');
  }

  return {
    challengeId: requireFilled(data, 'challenge_id'),
    expiresIn: requireNumber(data, 'expires_in'),
    resendAfter: requireNumber(data, 'resend_after'),
    emailMasked: requireFilled(data, 'email_masked'),
  };
}

export function parseStepUpGrant(data: unknown): StepUpGrant {
  if (!isPlainObject(data)) {
    throw drift('step-up grant is not an object');
  }

  return {
    token: requireFilled(data, 'step_up_token'),
    expiresIn: requireNumber(data, 'expires_in'),
  };
}
