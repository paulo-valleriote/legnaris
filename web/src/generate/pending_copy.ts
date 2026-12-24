import type { SheetKind } from '../api/models/plan';
import { message, messageWith } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';

export const EXCERPT_CODE_POINTS = 60;

const MINUTE_MS = 60_000;

export function conceptExcerpt(
  concept: string | undefined,
  limit: number = EXCERPT_CODE_POINTS,
): string | undefined {
  if (concept === undefined) {
    return undefined;
  }
  const text = concept.replace(/\s+/gu, ' ').trim();
  if (text === '') {
    return undefined;
  }
  const chars = Array.from(text);
  if (chars.length <= limit) {
    return text;
  }
  const head = chars.slice(0, limit);
  const space = head.lastIndexOf(' ');
  const kept = space > 0 ? head.slice(0, space) : head;
  return `${kept.join('').trimEnd()}\u2026`;
}

export function relativeAge(finishedAt: Date | undefined, now: number): string | undefined {
  if (finishedAt === undefined) {
    return undefined;
  }
  const time = finishedAt.getTime();
  if (Number.isNaN(time) || time > now) {
    return undefined;
  }
  const minutes = Math.floor((now - time) / MINUTE_MS);
  if (minutes < 1) {
    return message('time.justNow');
  }
  if (minutes < 60) {
    return messageWith('time.minutesAgo', { count: minutes });
  }
  const hours = Math.floor(minutes / 60);
  if (hours < 24) {
    return messageWith('time.hoursAgo', { count: hours });
  }
  return messageWith('time.daysAgo', { count: Math.floor(hours / 24) });
}

export function pendingCopy(
  prefix: 'pending.ready' | 'pending.progress' | 'pending.discardTitle',
  kind: SheetKind,
): string {
  const key: MessageKey = `${prefix}.${kind}`;
  return message(key);
}

export function alreadyInCopy(kind: SheetKind): string {
  const key: MessageKey = `generate.alreadyIn.${kind}`;
  return message(key);
}
