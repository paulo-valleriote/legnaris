import type { SheetKind } from '../api/models/plan';
import { authMessages } from './domains/auth';
import { billingMessages } from './domains/billing';
import { campaignsMessages } from './domains/campaigns';
import { commonMessages } from './domains/common';
import { feedbackMessages } from './domains/feedback';
import { generationMessages } from './domains/generation';
import { landingMessages } from './domains/landing';
import { sheetsMessages } from './domains/sheets';

export const messages = {
  ...commonMessages,
  ...authMessages,
  ...sheetsMessages,
  ...campaignsMessages,
  ...feedbackMessages,
  ...billingMessages,
  ...generationMessages,
  ...landingMessages,
} as const;

export type MessageKey = keyof typeof messages;

export type MessageValues = Readonly<Record<string, string | number>>;

export function message(key: MessageKey): string {
  return messages[key];
}

export function messageWith(key: MessageKey, values: MessageValues): string {
  return messages[key].replace(/\{(\w+)\}/g, (_match, name: string) => {
    const value = values[name];

    if (value === undefined) {
      throw new Error(`the copy "${key}" needs a value for "${name}"`);
    }

    return String(value);
  });
}

export type GenerationCopyKey =
  | 'generate.title'
  | 'generate.conceptLabel'
  | 'generation.resumeNotice'
  | 'generate.generating'
  | 'generate.stillWorkingBody'
  | 'generate.alreadySaved'
  | 'generate.previewTitle'
  | 'generate.previewNote';

export function generationCopy(key: GenerationCopyKey, kind: SheetKind): string {
  return messages[`${key}.${kind}`];
}
