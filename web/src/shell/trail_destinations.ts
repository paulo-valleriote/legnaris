import { CAMPAIGNS_PATH, SHEETS_PATH } from '../app/routes';
import type { SwitcherRow } from '../ui/switcher_rows';
import { ACCOUNT_PATH } from './nav_paths';
import type { TrailLevel } from './trail_model';

export interface PhoneDestinationCopy {
  readonly backTo: (name: string) => string;
  readonly sheets: string;
  readonly campaigns: string;
  readonly account: string;
}

export function phoneDestinations(
  levels: readonly TrailLevel[],
  copy: PhoneDestinationCopy,
): readonly SwitcherRow[] {
  const parent = levels.length >= 2 ? levels[levels.length - 2] : undefined;
  const parentHref = parent?.to;
  const rows: SwitcherRow[] = [];
  if (parent !== undefined && parentHref !== undefined) {
    rows.push({
      id: 'destination:back',
      label: copy.backTo(parent.label),
      href: parentHref,
      current: false,
    });
  }
  if (parentHref !== SHEETS_PATH) {
    rows.push({ id: 'destination:sheets', label: copy.sheets, href: SHEETS_PATH, current: false });
  }
  if (parentHref !== CAMPAIGNS_PATH) {
    rows.push({
      id: 'destination:campaigns',
      label: copy.campaigns,
      href: CAMPAIGNS_PATH,
      current: false,
    });
  }
  rows.push({ id: 'destination:account', label: copy.account, href: ACCOUNT_PATH, current: false });
  return rows;
}
