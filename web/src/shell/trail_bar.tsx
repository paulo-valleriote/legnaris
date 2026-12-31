import { useId, useRef } from 'react';
import { CAMPAIGNS_PATH, FEEDBACK_PATH, PLANS_PATH, SHEETS_PATH } from '../app/routes';
import { message, messageWith } from '../l10n/strings';
import { ChevronDownIcon, ChevronLeftIcon } from '../ui/icons';
import { useDisclosure } from '../ui/disclosure';
import { BrandMark } from './brand_mark';
import { ACCOUNT_PATH } from './nav_paths';
import { NavEntry } from './nav_entry';
import type { SessionNav } from './session_nav';
import { campaignOfSheet, switchableEntity } from './trail_model';
import { phoneDestinations } from './trail_destinations';
import { PhoneSwitcher } from './trail_phone_switcher';
import type { TrailLevel } from './trail_model';
import { LevelSwitcher } from './trail_switcher';
import { TrailTitleText, useTrailShape } from './trail_names';

export function TrailLevels({ levels }: { readonly levels: readonly TrailLevel[] }) {
  return (
    <ol className="lg-trail__levels">
      {levels.map((level, index) => {
        const current = index === levels.length - 1;
        const switchable = switchableEntity(levels, index);
        const switcher =
          switchable === undefined ? null : (
            <LevelSwitcher entity={switchable} campaignId={campaignOfSheet(levels, index)} />
          );
        if (current || level.to === undefined) {
          return (
            <li key={index} className="lg-trail__level lg-trail__level--current">
              <h1
                className="lg-trail__title"
                tabIndex={-1}
                aria-current="page"
                title={level.label}
                data-testid={
                  level.entity?.kind === 'sheet' && level.live === true ? 'sheet-name' : undefined
                }
              >
                <TrailTitleText
                  label={level.label}
                  hostsSheetName={level.entity?.kind === 'sheet'}
                />
              </h1>
              {switcher}
            </li>
          );
        }
        return (
          <li key={index} className="lg-trail__level">
            <NavEntry
              path={level.to}
              className="lg-trail__link lg-trail__parent"
              title={level.label}
            >
              {level.label}
            </NavEntry>
            {switcher}
          </li>
        );
      })}
    </ol>
  );
}

function TrailPath() {
  const shape = useTrailShape();
  if (shape.kind === 'roots') {
    return (
      <div className="lg-trail__trail">
        <NavEntry path={SHEETS_PATH} className="lg-trail__link">
          {message('nav.sheets')}
        </NavEntry>
        <NavEntry path={CAMPAIGNS_PATH} className="lg-trail__link">
          {message('nav.campaigns')}
        </NavEntry>
      </div>
    );
  }
  const levels = shape.kind === 'single' ? [shape.level] : shape.levels;
  return <TrailLevels levels={levels} />;
}

function PhoneTrailPath({ levels }: { readonly levels: readonly TrailLevel[] }) {
  const current = levels[levels.length - 1];
  const parent = levels.length >= 2 ? levels[levels.length - 2] : undefined;
  const parentTo = parent?.to;
  const destinations = phoneDestinations(levels, {
    backTo: (name) => messageWith('trail.backTo', { name }),
    sheets: message('nav.sheets'),
    campaigns: message('nav.campaigns'),
    account: message('nav.account'),
    feedback: message('nav.feedback'),
  });
  return (
    <>
      {parent !== undefined && parentTo !== undefined ? (
        <NavEntry
          path={parentTo}
          className="lg-trail__back"
          title={parent.label}
          ariaLabel={messageWith('trail.backTo', { name: parent.label })}
        >
          <ChevronLeftIcon />
        </NavEntry>
      ) : null}
      {current === undefined ? null : (
        <h1
          className="lg-trail__title lg-trail__title--phone"
          tabIndex={-1}
          aria-current="page"
          title={current.label}
          data-testid={
            current.entity?.kind === 'sheet' && current.live === true ? 'sheet-name' : undefined
          }
        >
          <TrailTitleText label={current.label} hostsSheetName={current.entity?.kind === 'sheet'} />
        </h1>
      )}
      {current?.entity === undefined ? null : (
        <PhoneSwitcher
          entity={current.entity}
          campaignId={campaignOfSheet(levels, levels.length - 1)}
          destinations={destinations}
        />
      )}
      {current?.entity?.kind === 'campaign' ? (
        <span className="lg-trail__chat" data-sheet-chat="" />
      ) : null}
    </>
  );
}

export function TrailBar({
  session,
  compact = false,
}: {
  readonly session: SessionNav;
  readonly compact?: boolean;
}) {
  const shape = useTrailShape();
  if (compact && shape.kind === 'path') {
    return (
      <nav className="lg-nav lg-trail" aria-label={message('nav.primaryLabel')}>
        <div className="lg-trail__bar">
          {session.authenticated ? <PhoneTrailPath levels={shape.levels} /> : null}
        </div>
      </nav>
    );
  }
  return <FullTrailBar session={session} />;
}

function FullTrailBar({ session }: { readonly session: SessionNav }) {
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
            <TrailPath />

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
                <NavEntry
                  path={FEEDBACK_PATH}
                  className="lg-trail__item"
                  onActivate={() => name.close()}
                >
                  {message('nav.feedback')}
                </NavEntry>
                <button
                  type="button"
                  className="lg-trail__item lg-trail__signout"
                  onClick={() => session.signOut(name.show)}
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
