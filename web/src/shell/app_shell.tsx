import { Outlet } from 'react-router-dom';
import { useRememberOriginPage } from './origin_page';
import { useStageThemeColor } from '../landing/use_stage_theme_color';
import { TopNav } from './top_nav';
import { TrailNamesProvider } from './trail_names';
import { PaymentIssueBanner } from './payment_banner';
import './shell.css';

export function AppShell() {
  useStageThemeColor();
  useRememberOriginPage();

  return (
    <TrailNamesProvider>
      <div className="lg-shell">
        <TopNav />
        <main className="lg-content">
          <div className="lg-content__inner">
            <PaymentIssueBanner />
            <Outlet />
          </div>
        </main>
      </div>
    </TrailNamesProvider>
  );
}
