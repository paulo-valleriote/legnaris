import { lazy, Suspense } from 'react';
import type { ReactElement } from 'react';
import { Navigate, Route, Routes } from 'react-router-dom';
import { AccountScreen } from '../account/account_screen';
import { AuthGate } from '../auth/auth_gate';
import { CampaignScreen } from '../campaign/campaign_screen';
import { CampaignsScreen } from '../campaign/campaigns_screen';
import { CampaignSheetRoute } from '../campaign/gm_sheet_screen';
import { FeedbackScreen } from '../feedback/feedback_screen';
import { GenerateScreen } from '../generate/generate_screen';
import { AppShell } from '../shell/app_shell';
import { NotFound } from '../shell/not_found';
import { SheetScreen } from '../sheet/sheet_screen';
import { SheetsScreen } from '../sheet/sheets_screen';
import { LegalScreen } from '../legal/legal_screen';
import { PrivacyScreen } from '../legal/privacy_screen';
import { SrdScreen } from '../legal/srd_screen';
import { PlansScreen } from '../plans/plans_screen';
import { JoinScreen } from '../join/join_screen';
import {
  CAMPAIGN_DETAIL_PATH,
  CAMPAIGN_NPC_PATH,
  CAMPAIGN_SHEET_PATH,
  CAMPAIGNS_PATH,
  CATALOG_PATH,
  DECLARED_ROUTES,
  DEMO_PATH,
  FEEDBACK_PATH,
  JOIN_PATH,
  LEGAL_PATH,
  LANDING_PATH,
  NOT_FOUND_PATH,
  OWN_SHEET_PATH,
  PLANS_PATH,
  PRIVACY_PATH,
  SHEETS_PATH,
  SRD_PATH,
} from './routes';

const DemoScreen = lazy(() => import('../landing/demo_screen'));

const SCREENS: Record<string, ReactElement> = {
  [LANDING_PATH]: <Navigate to={SHEETS_PATH} replace />,
  [SHEETS_PATH]: <SheetsScreen />,
  '/sheets/:id': <SheetScreen />,
  [OWN_SHEET_PATH]: <Navigate to={SHEETS_PATH} replace />,
  [CATALOG_PATH]: <Navigate to={SHEETS_PATH} replace />,
  '/account': <AccountScreen />,
  [JOIN_PATH]: <JoinScreen />,
  [PLANS_PATH]: <PlansScreen />,
  [FEEDBACK_PATH]: <FeedbackScreen />,
  [CAMPAIGNS_PATH]: <CampaignsScreen />,
  [CAMPAIGN_DETAIL_PATH]: <CampaignScreen />,
  [CAMPAIGN_SHEET_PATH]: <CampaignSheetRoute />,
  [CAMPAIGN_NPC_PATH]: <CampaignSheetRoute />,
  '/generate/:templateId': <GenerateScreen />,
  [DEMO_PATH]: (
    <Suspense fallback={null}>
      <DemoScreen />
    </Suspense>
  ),
  [PRIVACY_PATH]: <PrivacyScreen />,
  [SRD_PATH]: <SrdScreen />,
  [LEGAL_PATH]: <LegalScreen />,
  [NOT_FOUND_PATH]: <NotFound />,
};

export function AppRoutes() {
  const publicRoutes = DECLARED_ROUTES.filter((route) => route.audience === 'public');
  const sessionRoutes = DECLARED_ROUTES.filter((route) => route.audience === 'session');

  return (
    <Routes>
      {publicRoutes.map((route) => (
        <Route key={route.path} path={route.path} element={SCREENS[route.path]} />
      ))}
      <Route element={<AuthGate />}>
        <Route element={<AppShell />}>
          {sessionRoutes.map((route) => (
            <Route key={route.path} path={route.path} element={SCREENS[route.path]} />
          ))}
        </Route>
      </Route>
    </Routes>
  );
}
