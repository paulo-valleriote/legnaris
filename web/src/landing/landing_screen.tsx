import { useEffect, useRef, useState } from 'react';
import type { RefObject } from 'react';
import { Link } from 'react-router-dom';
import { useApiBaseUrl } from '../app/providers';
import { DEMO_PATH, LEGAL_PATH, PRIVACY_PATH, SIGN_IN_PATH, SRD_PATH } from '../app/routes';
import { message, messageWith } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';
import { CampaignPreview } from './campaign_preview';
import { HeroSheet, heroTitleLines } from './hero_sheet';
import { BrandMark } from '../shell/brand_mark';
import { ChevronDownIcon } from '../ui/icons';
import { reportCtaClick, reportHomeVisit } from './funnel_beacon';
import { signUpCtaPath } from './start_intent';
import { useStageThemeColor } from './use_stage_theme_color';
import './landing.css';

function useOutOfView(target: RefObject<HTMLElement | null>): boolean {
  const [outOfView, setOutOfView] = useState(typeof IntersectionObserver !== 'function');

  useEffect(() => {
    const node = target.current;
    if (node === null || typeof IntersectionObserver !== 'function') {
      return;
    }
    const observer = new IntersectionObserver(([entry]) => {
      if (entry !== undefined) {
        setOutOfView(!entry.isIntersecting);
      }
    });
    observer.observe(node);
    return () => observer.disconnect();
  }, [target]);

  return outOfView;
}

const HERO_SRCSET = ['/images/hero-lava-1280.webp 1280w', '/images/hero-lava-1920.webp 1920w'].join(
  ', ',
);

const FIFTH_SIGN_UP_PATH = signUpCtaPath('fifth');

const FAQ: readonly {
  readonly question: MessageKey;
  readonly answer: MessageKey;
  readonly link?: MessageKey;
}[] = [
  { question: 'landing.faq1Question', answer: 'landing.faq1Answer', link: 'landing.faq1Link' },
  { question: 'landing.faq2Question', answer: 'landing.faq2Answer' },
  { question: 'landing.faq3Question', answer: 'landing.faq3Answer' },
  { question: 'landing.faq4Question', answer: 'landing.faq4Answer' },
  { question: 'landing.faq5Question', answer: 'landing.faq5Answer' },
];

export function LandingScreen() {
  useStageThemeColor();
  const apiBaseUrl = useApiBaseUrl();

  useEffect(() => {
    reportHomeVisit(apiBaseUrl);
  }, [apiBaseUrl]);

  const onCtaClick = () => reportCtaClick(apiBaseUrl);
  const heroActions = useRef<HTMLDivElement>(null);
  const stickyShown = useOutOfView(heroActions);
  const [heroTitleFirst, heroTitleSecond] = heroTitleLines(message('landing.heroTitle'));

  return (
    <div className="lg-landing" data-testid="landing">
      <header className="lg-landing__hero">
        <div className="lg-landing__hero-visual" aria-hidden="true">
          <img
            className="lg-landing__photo"
            src="/images/hero-lava-1920.webp"
            srcSet={HERO_SRCSET}
            sizes="100vw"
            width={1920}
            height={1080}
            alt=""
            decoding="async"
            fetchPriority="high"
          />
          <div className="lg-landing__scrim" />
        </div>

        <div className="lg-landing__bar">
          <Link className="lg-landing__brand" to="/" aria-label={message('app.name')}>
            <span className="lg-landing__mark" aria-hidden="true">
              <BrandMark />
            </span>
            <span className="lg-landing__brand-name">{message('app.name')}</span>
          </Link>
          <Link className="lg-landing__cta lg-landing__cta--outline" to={SIGN_IN_PATH}>
            {message('auth.submitLogin')}
          </Link>
        </div>

        <div className="lg-landing__hero-body">
          <div className="lg-landing__hero-copy">
            <h1 className="lg-landing__hero-title">
              <span className="lg-landing__hero-title-line">{heroTitleFirst}</span>
              {heroTitleSecond === '' ? null : ' '}
              {heroTitleSecond === '' ? null : (
                <span className="lg-landing__hero-title-line">{heroTitleSecond}</span>
              )}
            </h1>
            <div className="lg-landing__actions" ref={heroActions}>
              <Link className="lg-landing__cta lg-landing__cta--primary" to={DEMO_PATH}>
                {message('landing.tryDemo')}
              </Link>
              <Link
                className="lg-landing__cta lg-landing__cta--outline"
                to={FIFTH_SIGN_UP_PATH}
                onClick={onCtaClick}
              >
                {message('landing.create')}
              </Link>
              <span className="lg-landing__badge">{message('landing.badge')}</span>
            </div>
          </div>
          <HeroSheet />
        </div>
      </header>

      <main>
        <section
          className="lg-landing__section lg-landing__section--band"
          aria-labelledby="gm-title"
          data-testid="landing-gm"
        >
          <div className="lg-landing__inner lg-landing__gm">
            <div className="lg-landing__gm-intro">
              <h2 className="lg-landing__title" id="gm-title">
                {message('landing.gmTitle')}
              </h2>
              <p className="lg-landing__text lg-landing__lead">{message('landing.gmLead')}</p>
            </div>
            <CampaignPreview />
          </div>
        </section>

        <section className="lg-landing__section" aria-labelledby="faq-title">
          <div className="lg-landing__inner lg-landing__split">
            <h2 className="lg-landing__title" id="faq-title">
              {message('landing.faqTitle')}
            </h2>
            <div className="lg-landing__faq">
              {FAQ.map((entry) => (
                <details className="lg-landing__faq-item" key={entry.question}>
                  <summary className="lg-landing__faq-question">
                    <span>{message(entry.question)}</span>
                    <span className="lg-landing__faq-chevron">
                      <ChevronDownIcon />
                    </span>
                  </summary>
                  <p className="lg-landing__text lg-landing__faq-answer">
                    {message(entry.answer)}
                    {entry.link === undefined ? null : (
                      <>
                        {' '}
                        <Link className="lg-landing__text-link" to={SRD_PATH}>
                          {message(entry.link)}
                        </Link>
                      </>
                    )}
                  </p>
                </details>
              ))}
            </div>
          </div>
        </section>
      </main>

      <div
        className={`lg-landing__sticky${stickyShown ? ' lg-landing__sticky--shown' : ''}`}
        data-testid="landing-sticky-cta"
        inert={!stickyShown}
      >
        <Link
          className="lg-landing__cta lg-landing__cta--primary"
          to={FIFTH_SIGN_UP_PATH}
          onClick={onCtaClick}
        >
          {message('landing.create')}
        </Link>
      </div>

      <footer
        className="lg-landing__section lg-landing__close"
        aria-label={message('landing.footerLabel')}
      >
        <div className="lg-landing__inner lg-landing__close-body">
          <h2 className="lg-landing__title lg-landing__close-title">
            {message('landing.closeTitle')}
          </h2>
          <div className="lg-landing__actions">
            <Link
              className="lg-landing__cta lg-landing__cta--primary"
              to={FIFTH_SIGN_UP_PATH}
              onClick={onCtaClick}
            >
              {message('landing.create')}
            </Link>
          </div>
        </div>
        <div className="lg-landing__inner lg-landing__legal">
          <small className="lg-landing__copyright">
            {messageWith('landing.copyright', { year: new Date().getFullYear() })}
          </small>
          <div className="lg-landing__legal-links">
            <Link className="lg-landing__legal-link" to={PRIVACY_PATH}>
              {message('landing.footer.privacy')}
            </Link>
            <Link className="lg-landing__legal-link" to={LEGAL_PATH}>
              {message('landing.footer.licenses')}
            </Link>
            <Link className="lg-landing__legal-link" to={SRD_PATH}>
              {message('landing.footer.srd')}
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
