import type { TemplateLicense } from '../api/models/license';
import { LEGAL_PATH, SRD_PATH } from '../app/routes';
import type { MessageKey } from '../l10n/strings';
import { message } from '../l10n/strings';

const LABEL_KEYS = {
  own: 'catalog.licenseOwn',
  'cc-by-4.0': 'catalog.licenseCcBy',
  orc: 'catalog.licenseOrc',
} as const satisfies Record<TemplateLicense, MessageKey>;

export function licenseLabel(license: TemplateLicense): string {
  return message(LABEL_KEYS[license]);
}

export function licenseHref(license: TemplateLicense): string {
  switch (license) {
    case 'cc-by-4.0':
      return SRD_PATH;
    case 'orc':
      return `${LEGAL_PATH}#orc`;
    case 'own':
      return `${LEGAL_PATH}#original`;
  }
}

export interface LicenseBadgeProps {
  readonly license: TemplateLicense;
}

export function LicenseBadge({ license }: LicenseBadgeProps) {
  const variant = license === 'own' ? ' lg-license-badge--own' : '';

  return (
    <span className={`lg-license-badge${variant}`} data-testid={`license-badge-${license}`}>
      {licenseLabel(license)}
    </span>
  );
}
