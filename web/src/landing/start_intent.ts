import { SIGN_UP_PATH } from '../app/routes';

export const START_PARAM = 'start';

export const FIFTH_TEMPLATE_ID = 'fifth_character_v1';

const START_INTENTS = ['fifth', 'fantasy'] as const;

export type StartIntent = (typeof START_INTENTS)[number];

export function signUpCtaPath(intent: StartIntent): string {
  return `${SIGN_UP_PATH}?${START_PARAM}=${encodeURIComponent(intent)}`;
}

export function readStartIntent(params: URLSearchParams): StartIntent | null {
  const value = params.get(START_PARAM);
  return START_INTENTS.find((intent) => intent === value) ?? null;
}
