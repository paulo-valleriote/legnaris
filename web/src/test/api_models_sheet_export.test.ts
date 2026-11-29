import { describe, expect, it } from 'vitest';
import { exportFileNameFromDisposition } from '../api/models/sheet_export';

describe('Content-Disposition download name (LGN-450 contract)', () => {
  it('Happy path: the RFC 5987 filename* wins over the plain ASCII fallback', () => {
    expect(
      exportFileNameFromDisposition(
        'attachment; filename="aragorn.json"; filename*=UTF-8\'\'Aragorn%20the%20Ranger.json',
      ),
    ).toBe('Aragorn the Ranger.json');
  });

  it('Edge: an unencoded extended value is still read', () => {
    expect(exportFileNameFromDisposition("attachment; filename*=UTF-8''plain.json")).toBe(
      'plain.json',
    );
  });

  it('Edge: without filename* the quoted filename is used', () => {
    expect(exportFileNameFromDisposition('attachment; filename="aragorn.json"')).toBe(
      'aragorn.json',
    );
  });

  it('Edge: an unquoted filename is read to the next separator', () => {
    expect(exportFileNameFromDisposition('attachment; filename=aragorn.json; size=12')).toBe(
      'aragorn.json',
    );
  });

  it('Edge: a quoted escaped character is unescaped', () => {
    expect(exportFileNameFromDisposition('attachment; filename="say \\"hi\\".json"')).toBe(
      'say "hi".json',
    );
  });

  it('Edge: a directory-looking value keeps only the last segment', () => {
    expect(
      exportFileNameFromDisposition("attachment; filename*=UTF-8''..%2F..%2Fetc%2Fpasswd"),
    ).toBe('passwd');
  });

  it('Edge: a missing header or an unsupported encoding has no name', () => {
    expect(exportFileNameFromDisposition(undefined)).toBeUndefined();
    expect(exportFileNameFromDisposition('attachment')).toBeUndefined();
    expect(
      exportFileNameFromDisposition("attachment; filename*=UTF-8''bad%zz.json"),
    ).toBeUndefined();
  });

  it('Edge: a header that names only parent folders has no usable name', () => {
    expect(exportFileNameFromDisposition('attachment; filename=".."')).toBeUndefined();
    expect(exportFileNameFromDisposition('attachment; filename="folder/"')).toBeUndefined();
  });
});
