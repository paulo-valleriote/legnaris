import { Link } from 'react-router-dom';
import type { UseQueryResult } from '@tanstack/react-query';
import type { LicenseSection } from '../api/models/license';
import { licenseAnchor } from '../api/models/license';
import { SRD_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import { PageHeader } from '../ui/page_header';
import { ErrorState, LoadingState } from '../ui/state';
import { useLicenses } from './queries';
import './legal.css';

export const ORIGINAL_ANCHOR = 'original';

type LegalPhase =
  | { readonly kind: 'loading' }
  | { readonly kind: 'error' }
  | { readonly kind: 'loaded'; readonly sections: readonly LicenseSection[] };

function resolvePhase(query: UseQueryResult<LicenseSection[], Error>): LegalPhase {
  if (query.isPending) {
    return { kind: 'loading' };
  }

  const sections = query.data ?? [];
  if (query.isError || sections.length === 0) {
    return { kind: 'error' };
  }

  return { kind: 'loaded', sections };
}

interface LicenseBlockProps {
  readonly label: string;
  readonly text: string;
}

function LicenseBlock({ label, text }: LicenseBlockProps) {
  return (
    <div className="lg-legal__block">
      <h3 className="lg-legal__block-label">{label}</h3>
      <p className="lg-legal__text">{text}</p>
    </div>
  );
}

interface LicenseSectionViewProps {
  readonly section: LicenseSection;
}

function LicenseSectionView({ section }: LicenseSectionViewProps) {
  const anchor = licenseAnchor(section.id);
  const changes = section.changes;
  const attribution =
    section.attribution === section.notice || section.attribution === changes
      ? undefined
      : section.attribution;

  return (
    <section className="lg-legal__section" id={anchor} aria-labelledby={`${anchor}-title`}>
      <h2 className="lg-legal__section-title" id={`${anchor}-title`}>
        {section.title}
      </h2>
      <LicenseBlock label={message('legal.notice')} text={section.notice} />
      {changes === undefined ? null : (
        <LicenseBlock label={message('legal.changes')} text={changes} />
      )}
      {attribution === undefined ? null : (
        <LicenseBlock label={message('legal.attribution')} text={attribution} />
      )}
      <LicenseBlock label={message('legal.reserved')} text={section.reservedMaterial} />
      {section.id === 'cc-by-4.0' ? (
        <p className="lg-legal__links">
          <Link to={SRD_PATH}>{message('legal.openSrd')}</Link>
        </p>
      ) : null}
      <p className="lg-legal__top">
        <a href="#top">{message('legal.backToTop')}</a>
      </p>
    </section>
  );
}

export function LegalScreen() {
  const query = useLicenses();
  const phase = resolvePhase(query);

  const onRetry = () => {
    void query.refetch();
  };

  return (
    <main className="lg-legal" id="top">
      <div className="lg-legal__inner">
        <PageHeader
          title={message('legal.title')}
          backTo="/"
          backLabel={message('legal.backHome')}
        />
        {phase.kind === 'loading' ? (
          <LoadingState label={message('legal.loading')} />
        ) : phase.kind === 'error' ? (
          <ErrorState message={message('legal.error')} onRetry={onRetry} />
        ) : (
          <article className="lg-legal__body">
            <p className="lg-legal__intro">{message('legal.intro')}</p>
            <nav className="lg-legal__toc" aria-label={message('legal.tocLabel')}>
              <p className="lg-legal__toc-title">{message('legal.tocLabel')}</p>
              <a href={`#${ORIGINAL_ANCHOR}`}>{message('legal.originalTitle')}</a>
              {phase.sections.map((section) => (
                <a key={section.id} href={`#${licenseAnchor(section.id)}`}>
                  {section.title}
                </a>
              ))}
            </nav>
            <div className="lg-legal__note" id={ORIGINAL_ANCHOR}>
              <strong>{message('legal.originalTitle')}</strong> {message('legal.originalNote')}
            </div>
            {phase.sections.map((section) => (
              <LicenseSectionView key={section.id} section={section} />
            ))}
          </article>
        )}
      </div>
    </main>
  );
}
