import { drift, isPlainObject, optionalString, requireString } from '../parse';

export const TEMPLATE_LICENSES = ['own', 'cc-by-4.0', 'orc'] as const;

export type TemplateLicense = (typeof TEMPLATE_LICENSES)[number];

export interface LicenseSection {
  readonly id: string;
  readonly title: string;
  readonly notice: string;
  readonly attribution?: string;
  readonly changes?: string;
  readonly reservedMaterial: string;
}

export function isTemplateLicense(value: string): value is TemplateLicense {
  return (TEMPLATE_LICENSES as readonly string[]).includes(value);
}

export function licenseAnchor(id: string): string {
  return id.replaceAll('.', '-');
}

function parseSection(value: unknown): LicenseSection {
  if (!isPlainObject(value)) {
    throw drift('license section is not an object');
  }

  return {
    id: requireString(value, 'id'),
    title: requireString(value, 'title'),
    notice: requireString(value, 'notice'),
    reservedMaterial: requireString(value, 'reserved_material'),
    attribution: optionalString(value, 'attribution'),
    changes: optionalString(value, 'changes'),
  };
}

export function parseLicenseSections(payload: unknown): LicenseSection[] {
  if (!Array.isArray(payload)) {
    throw drift('license payload is not a list');
  }

  return payload.map((entry) => parseSection(entry));
}
