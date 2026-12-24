import { describe, expect, it } from 'vitest';
import { DefensiveParseFailure } from '../api/errors';
import { parseOwnedSheet, parseOwnedSheetList } from '../api/models/sheet';
import { sheetPayload } from './sheet_fixtures';

describe('owned sheet summary decoder', () => {
  it('Edge: an absent summary decodes to undefined, not an empty string', () => {
    const sheet = parseOwnedSheet(sheetPayload());

    expect(sheet.summary).toBeUndefined();
  });

  it('Edge: a non-string summary is drift', () => {
    expect(() => parseOwnedSheet(sheetPayload({ summary: 3 }))).toThrow(DefensiveParseFailure);
    expect(() => parseOwnedSheet(sheetPayload({ summary: null }))).toThrow(DefensiveParseFailure);
    expect(() => parseOwnedSheet(sheetPayload({ summary: ['Wizard 3'] }))).toThrow(
      DefensiveParseFailure,
    );
  });

  it('Edge: an empty summary is kept as the empty string', () => {
    expect(parseOwnedSheet(sheetPayload({ summary: '' })).summary).toBe('');
  });

  it('Edge: a non-object payload is drift', () => {
    expect(() => parseOwnedSheet('sheet')).toThrow(DefensiveParseFailure);
  });

  it('Error: a list that is not an array is drift', () => {
    expect(() => parseOwnedSheetList({ data: [] })).toThrow(DefensiveParseFailure);
  });

  it('Happy path: a character summary and a stat block CR survive decoding', () => {
    const list = parseOwnedSheetList([
      sheetPayload({ summary: 'Wizard 3' }),
      sheetPayload({ id: 'other-sheet', summary: 'CR 1/4' }),
    ]);

    expect(list.map((sheet) => sheet.summary)).toEqual(['Wizard 3', 'CR 1/4']);
    expect(list[0]?.name).toBeDefined();
  });
});
