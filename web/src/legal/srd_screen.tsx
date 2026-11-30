import { Link } from 'react-router-dom';
import type { UseQueryResult } from '@tanstack/react-query';
import type { LicenseSection } from '../api/models/license';
import { LEGAL_PATH } from '../app/routes';
import { message } from '../l10n/strings';
import { PageHeader } from '../ui/page_header';
import { ErrorState, LoadingState } from '../ui/state';
import { useLicenses } from './queries';
import './privacy.css';

const CC_BY_SECTION_ID = 'cc-by-4.0';

type SrdPhase =
  | { readonly kind: 'loading' }
  | { readonly kind: 'error' }
  | { readonly kind: 'loaded'; readonly section: LicenseSection };

function resolvePhase(query: UseQueryResult<LicenseSection[], Error>): SrdPhase {
  if (query.isPending) {
    return { kind: 'loading' };
  }

  const section = (query.data ?? []).find((candidate) => candidate.id === CC_BY_SECTION_ID);
  if (query.isError || section === undefined) {
    return { kind: 'error' };
  }

  return { kind: 'loaded', section };
}

/**
 * The SRD attribution keeps its own route. Both paragraphs come from the CC BY 4.0
 * section of `GET /licenses`, so the page can never drift from the license text.
 */
export function SrdScreen() {
  const query = useLicenses();
  const phase = resolvePhase(query);

  const onRetry = () => {
    void query.refetch();
  };

  return (
    <main className="lg-privacy">
      <div className="lg-privacy__inner">
        <PageHeader title={message('srd.title')} backTo="/" backLabel={message('legal.backHome')} />
        <article className="lg-privacy__body">
          {phase.kind === 'loading' ? (
            <LoadingState label={message('legal.loading')} />
          ) : phase.kind === 'error' ? (
            <ErrorState message={message('legal.error')} onRetry={onRetry} />
          ) : (
            <>
              <p>{phase.section.notice}</p>
              {phase.section.changes === undefined ? null : <p>{phase.section.changes}</p>}
              <p>
                <Link to={LEGAL_PATH}>{message('legal.allLicenses')}</Link>
              </p>
            </>
          )}
        </article>
      </div>
    </main>
  );
}
