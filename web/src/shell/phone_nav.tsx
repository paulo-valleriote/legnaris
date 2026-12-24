import { useId, useRef } from 'react';
import type { ReactNode } from 'react';
import { CAMPAIGNS_PATH, PLANS_PATH, SHEETS_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import { ChevronRightIcon, MenuIcon } from '../ui/icons';
import { useDisclosure } from '../ui/disclosure';
import { BrandMark } from './brand_mark';
import { ACCOUNT_PATH } from './nav_paths';
import { NavEntry } from './nav_entry';
import { AccountIcon, CampaignsIcon, PlansIcon, SheetIcon, SignOutIcon } from './nav_icons';
import type { SessionNav } from './session_nav';
import { TrailTitleText, useTrailShape } from './trail_names';

function EntryContent({ label, icon }: { readonly label: string; readonly icon: ReactNode }) {
  return (
    <>
      <span className="lg-nav__icon" aria-hidden="true">
        {icon}
      </span>
      <span className="lg-nav__label">{label}</span>
      <span className="lg-nav__chevron" aria-hidden="true">
        <ChevronRightIcon />
      </span>
    </>
  );
}

export function PhoneNav({ session }: { readonly session: SessionNav }) {
  const shape = useTrailShape();
  const current =
    shape.kind === 'roots'
      ? undefined
      : shape.kind === 'single'
        ? shape.level
        : shape.levels[shape.levels.length - 1];
  const title = current?.label ?? null;
  const menuTrigger = useRef<HTMLButtonElement>(null);
  const menuPanel = useRef<HTMLDivElement>(null);
  const menu = useDisclosure(menuTrigger, menuPanel);
  const menuId = useId();
  const close = () => menu.close();

  return (
    <nav className="lg-nav" aria-label={message('nav.primaryLabel')}>
      <div className="lg-nav__brand">
        <span className="lg-nav__mark" aria-hidden="true">
          <BrandMark />
        </span>
        {title === null ? (
          <span className="lg-nav__brand-text">
            <span className="lg-nav__wordmark">{message('app.name')}</span>
            <span className="lg-nav__tagline">{message('nav.tagline')}</span>
          </span>
        ) : (
          <h1
            className="lg-nav__title"
            aria-current="page"
            data-testid={
              current?.entity?.kind === 'sheet' && current.live === true ? 'sheet-name' : undefined
            }
          >
            <TrailTitleText label={title} hostsSheetName={current?.entity?.kind === 'sheet'} />
          </h1>
        )}
      </div>

      <button
        ref={menuTrigger}
        type="button"
        className="lg-nav__menu-toggle"
        aria-label={message('nav.menu')}
        aria-expanded={menu.open}
        aria-controls={menuId}
        onClick={menu.toggle}
      >
        <MenuIcon />
      </button>
      <div ref={menuPanel} id={menuId} className="lg-nav__menu" hidden={!menu.open}>
        {session.authenticated && (
          <div className="lg-nav__group">
            <p className="lg-nav__group-label">{message('nav.sectionWorkspace')}</p>
            <NavEntry path={SHEETS_PATH} className="lg-nav__link" onActivate={close}>
              <EntryContent label={message('nav.sheets')} icon={<SheetIcon />} />
            </NavEntry>
            <NavEntry path={PLANS_PATH} className="lg-nav__link" onActivate={close}>
              <EntryContent label={message('nav.plans')} icon={<PlansIcon />} />
            </NavEntry>
            <NavEntry path={CAMPAIGNS_PATH} className="lg-nav__link" onActivate={close}>
              <EntryContent label={message('nav.campaigns')} icon={<CampaignsIcon />} />
            </NavEntry>
            <NavEntry path={ACCOUNT_PATH} className="lg-nav__link" onActivate={close}>
              <EntryContent label={message('nav.account')} icon={<AccountIcon />} />
            </NavEntry>
          </div>
        )}

        <div className="lg-nav__footer">
          {session.authenticated && (
            <div className="lg-nav__signout-wrap">
              <button
                type="button"
                className="lg-nav__action lg-nav__signout"
                onClick={session.signOut}
                disabled={session.signingOut}
                aria-busy={session.signingOut ? true : undefined}
                aria-describedby={session.signOutFailed ? session.signOutFailureId : undefined}
              >
                <span className="lg-nav__icon" aria-hidden="true">
                  {session.signingOut ? <span className="lg-spinner" /> : <SignOutIcon />}
                </span>
                <span className="lg-nav__label">
                  {session.signingOut ? message('common.signingOut') : message('nav.logout')}
                </span>
              </button>
              {session.signOutFailed ? (
                <p className="lg-nav__error" id={session.signOutFailureId} role="alert">
                  {message('common.signOutFailed')}
                </p>
              ) : null}
            </div>
          )}
        </div>
      </div>
    </nav>
  );
}
