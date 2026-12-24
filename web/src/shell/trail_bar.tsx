import { useId, useRef } from 'react';
import { CAMPAIGNS_PATH, PLANS_PATH, SHEETS_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import { ChevronDownIcon } from '../ui/icons';
import { useDisclosure } from '../ui/disclosure';
import { BrandMark } from './brand_mark';
import { ACCOUNT_PATH } from './nav_paths';
import { NavEntry } from './nav_entry';
import { useSessionNav } from './session_nav';

export function TrailBar() {
  const session = useSessionNav();
  const markTrigger = useRef<HTMLButtonElement>(null);
  const markPanel = useRef<HTMLDivElement>(null);
  const mark = useDisclosure(markTrigger, markPanel);
  const nameTrigger = useRef<HTMLButtonElement>(null);
  const namePanel = useRef<HTMLDivElement>(null);
  const name = useDisclosure(nameTrigger, namePanel);
  const markMenuId = useId();
  const nameMenuId = useId();

  return (
    <nav className="lg-nav lg-trail" aria-label={message('nav.primaryLabel')}>
      <div className="lg-trail__bar">
        <div className="lg-trail__mark-wrap">
          <button
            ref={markTrigger}
            type="button"
            className="lg-trail__mark"
            aria-label={message('nav.markMenu')}
            aria-expanded={mark.open}
            aria-controls={markMenuId}
            onClick={mark.toggle}
          >
            <BrandMark />
          </button>
          <div
            ref={markPanel}
            id={markMenuId}
            className="lg-trail__menu lg-trail__menu--start"
            hidden={!mark.open}
          >
            {session.authenticated && (
              <>
                <NavEntry
                  path={SHEETS_PATH}
                  className="lg-trail__item"
                  onActivate={() => mark.close()}
                >
                  {message('nav.sheets')}
                </NavEntry>
                <NavEntry
                  path={CAMPAIGNS_PATH}
                  className="lg-trail__item"
                  onActivate={() => mark.close()}
                >
                  {message('nav.campaigns')}
                </NavEntry>
              </>
            )}
          </div>
        </div>

        {session.authenticated && (
          <>
            <div className="lg-trail__trail">
              <NavEntry path={SHEETS_PATH} className="lg-trail__link">
                {message('nav.sheets')}
              </NavEntry>
              <NavEntry path={CAMPAIGNS_PATH} className="lg-trail__link">
                {message('nav.campaigns')}
              </NavEntry>
            </div>

            <div className="lg-trail__name-wrap">
              <button
                ref={nameTrigger}
                type="button"
                className="lg-trail__name"
                aria-expanded={name.open}
                aria-controls={nameMenuId}
                onClick={name.toggle}
              >
                <span className="lg-trail__name-label">
                  {session.username ?? message('nav.account')}
                </span>
                <span className="lg-trail__name-chevron" aria-hidden="true">
                  <ChevronDownIcon />
                </span>
              </button>
              <div
                ref={namePanel}
                id={nameMenuId}
                className="lg-trail__menu lg-trail__menu--end"
                hidden={!name.open}
              >
                <NavEntry
                  path={ACCOUNT_PATH}
                  className="lg-trail__item"
                  onActivate={() => name.close()}
                >
                  {message('nav.account')}
                </NavEntry>
                <NavEntry
                  path={PLANS_PATH}
                  className="lg-trail__item"
                  onActivate={() => name.close()}
                >
                  {message('nav.plans')}
                </NavEntry>
                <button
                  type="button"
                  className="lg-trail__item lg-trail__signout"
                  onClick={session.signOut}
                  disabled={session.signingOut}
                  aria-busy={session.signingOut ? true : undefined}
                  aria-describedby={session.signOutFailed ? session.signOutFailureId : undefined}
                >
                  {session.signingOut ? message('common.signingOut') : message('nav.logout')}
                </button>
                {session.signOutFailed ? (
                  <p className="lg-trail__error" id={session.signOutFailureId} role="alert">
                    {message('common.signOutFailed')}
                  </p>
                ) : null}
              </div>
            </div>
          </>
        )}
      </div>
    </nav>
  );
}
