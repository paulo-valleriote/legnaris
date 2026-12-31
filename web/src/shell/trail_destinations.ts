import { CAMPAIGNS_PATH, FEEDBACK_PATH, SHEETS_PATH } from '../app/routes';
import type { SwitcherRow } from '../ui/switcher_rows';
import { ACCOUNT_PATH } from './nav_paths';
import type { TrailLevel } from './trail_model';

export interface PhoneDestinationCopy {
  readonly backTo: (name: string) => string;
  readonly sheets: string;
  readonly campaigns: string;
  readonly account: string;
  readonly feedback: string;
}

function destination(id: string, label: string, href: string): SwitcherRow {
  return { id: `destination:${id}`, label, href, current: false };
}

export function phoneDestinations(
  levels: readonly TrailLevel[],
  copy: PhoneDestinationCopy,
): readonly SwitcherRow[] {
  const parent = levels.length >= 2 ? levels[levels.length - 2] : undefined;
  const parentHref = parent?.to;
  const rows: SwitcherRow[] = [];
  if (parent !== undefined && parentHref !== undefined) {
    rows.push(destination('back', copy.backTo(parent.label), parentHref));
  }
  if (parentHref !== SHEETS_PATH) {
    rows.push(destination('sheets', copy.sheets, SHEETS_PATH));
  }
  if (parentHref !== CAMPAIGNS_PATH) {
    rows.push(destination('campaigns', copy.campaigns, CAMPAIGNS_PATH));
  }
  rows.push(destination('account', copy.account, ACCOUNT_PATH));
  rows.push(destination('feedback', copy.feedback, FEEDBACK_PATH));
  return rows;
}
