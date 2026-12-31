export type RouteAudience = 'public' | 'session';

export interface DeclaredRoute {
  readonly path: string;
  readonly label: string;
  readonly audience: RouteAudience;
  readonly deepLink: true;
  readonly notFound: boolean;
}

export const LANDING_PATH = '/';

export const SHEETS_PATH = '/sheets';

export const CATALOG_PATH = '/catalog';

export const OWN_SHEET_PATH = '/your-sheet';

export const DEMO_PATH = '/demo';

export const SIGN_IN_PATH = '/sign-in';
export const SIGN_UP_PATH = '/sign-up';
export const FORGOT_PASSWORD_PATH = '/forgot-password';
export const RESET_PASSWORD_PATH = '/reset-password';

export const PLANS_PATH = '/plans';

export const JOIN_PATH = '/join/:code';

export const CAMPAIGNS_PATH = '/campaigns';

export const CAMPAIGN_DETAIL_PATH = '/campaigns/:id';

export const CAMPAIGN_SHEET_PATH = '/campaigns/:id/sheets/:sheetId';

export const CAMPAIGN_NPC_PATH = '/campaigns/:id/npcs/:sheetId';

export const PRIVACY_PATH = '/privacy';

export const SRD_PATH = '/srd';

export const FEEDBACK_PATH = '/feedback';

export const LEGAL_PATH = '/legal';

export const NOT_FOUND_PATH = '*';

export const DECLARED_ROUTES: readonly DeclaredRoute[] = [
  { path: LANDING_PATH, label: 'Home', audience: 'session', deepLink: true, notFound: false },
  { path: SHEETS_PATH, label: 'Sheets', audience: 'session', deepLink: true, notFound: false },
  { path: '/sheets/:id', label: 'Sheet', audience: 'session', deepLink: true, notFound: false },
  {
    path: OWN_SHEET_PATH,
    label: 'Your sheet (redirect)',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  {
    path: CATALOG_PATH,
    label: 'Catalog (redirect)',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  { path: '/account', label: 'Account', audience: 'session', deepLink: true, notFound: false },
  {
    path: JOIN_PATH,
    label: 'Join campaign',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  { path: PLANS_PATH, label: 'Plans', audience: 'session', deepLink: true, notFound: false },
  { path: FEEDBACK_PATH, label: 'Feedback', audience: 'session', deepLink: true, notFound: false },
  {
    path: CAMPAIGNS_PATH,
    label: 'Campaigns',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  {
    path: CAMPAIGN_DETAIL_PATH,
    label: 'Campaign',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  {
    path: CAMPAIGN_SHEET_PATH,
    label: 'Campaign sheet',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  {
    path: CAMPAIGN_NPC_PATH,
    label: 'Campaign NPC',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  {
    path: '/generate/:templateId',
    label: 'Generate',
    audience: 'session',
    deepLink: true,
    notFound: false,
  },
  {
    path: DEMO_PATH,
    label: 'Live demo',
    audience: 'public',
    deepLink: true,
    notFound: false,
  },
  {
    path: PRIVACY_PATH,
    label: 'Privacy policy',
    audience: 'public',
    deepLink: true,
    notFound: false,
  },
  {
    path: SRD_PATH,
    label: 'SRD attribution',
    audience: 'public',
    deepLink: true,
    notFound: false,
  },
  {
    path: LEGAL_PATH,
    label: 'Licenses & attribution',
    audience: 'public',
    deepLink: true,
    notFound: false,
  },
  { path: NOT_FOUND_PATH, label: 'Not found', audience: 'session', deepLink: true, notFound: true },
];
