import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { downloadJson, sheetExportName } from '../sheet/export_file';

describe('sheet export file name (LGN-450)', () => {
  it('Happy path: the sheet name becomes a JSON file name', () => {
    expect(sheetExportName('Aragorn')).toBe('Aragorn.json');
  });

  it('Edge: a trimmed name keeps its internal spaces', () => {
    expect(sheetExportName('  Lady  Galadriel ')).toBe('Lady Galadriel.json');
  });

  it('Edge: path and reserved characters are replaced, never kept', () => {
    expect(sheetExportName('a/b\\c:d*e?f"g<h>i|j')).toBe('a-b-c-d-e-f-g-h-i-j.json');
  });

  it('Edge: control characters are replaced', () => {
    expect(sheetExportName('a\u0000b\u001fc')).toBe('a-b-c.json');
  });

  it('Edge: a name that leads with dots cannot escape as a hidden or parent file', () => {
    expect(sheetExportName('../../etc/passwd')).toBe('-..-etc-passwd.json');
    expect(sheetExportName('..hidden')).toBe('hidden.json');
  });

  it('Edge: an empty or blank name falls back to a plain file name', () => {
    expect(sheetExportName('')).toBe('sheet.json');
    expect(sheetExportName('   ')).toBe('sheet.json');
  });

  it('Edge: a very long name is cut to a file system safe length', () => {
    const name = sheetExportName('x'.repeat(400));

    expect(name).toBe(`${'x'.repeat(120)}.json`);
  });
});

describe('sheet export download (LGN-450)', () => {
  const createObjectURL = vi.fn<(blob: Blob) => string>(() => 'blob:sheet');
  const revokeObjectURL = vi.fn();

  beforeEach(() => {
    createObjectURL.mockClear();
    revokeObjectURL.mockClear();
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL }));
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('Happy path: the body is offered as a JSON file named after the sheet', async () => {
    const click = vi
      .spyOn(HTMLAnchorElement.prototype, 'click')
      .mockImplementation(() => undefined);

    downloadJson('Aragorn.json', '{"schema_version":1}');

    expect(createObjectURL).toHaveBeenCalledTimes(1);
    const blob = createObjectURL.mock.calls[0]?.[0];
    expect(blob.type).toBe('application/json');
    await expect(blob.text()).resolves.toBe('{"schema_version":1}');
    expect(click).toHaveBeenCalledTimes(1);
    expect(document.querySelector('a[download="Aragorn.json"]')).toBeNull();
    await vi.waitFor(() => expect(revokeObjectURL).toHaveBeenCalledWith('blob:sheet'));
  });

  it('Edge: an empty body still downloads a file instead of failing', async () => {
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined);

    downloadJson('sheet.json', '');

    expect(createObjectURL).toHaveBeenCalledTimes(1);
    await vi.waitFor(() => expect(revokeObjectURL).toHaveBeenCalled());
  });
});
