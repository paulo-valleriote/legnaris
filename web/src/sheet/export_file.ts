const RESERVED_FILE_CHARS = '\\/:*?"<>|';
const MAX_BASE_LENGTH = 120;

function isReserved(char: string): boolean {
  const code = char.charCodeAt(0);
  return code < 32 || code === 127 || RESERVED_FILE_CHARS.includes(char);
}

export function sheetExportName(name: string): string {
  const cleaned = Array.from(name, (char) => (isReserved(char) ? '-' : char))
    .join('')
    .replace(/\s+/g, ' ')
    .replace(/^\.+/, '')
    .trim()
    .slice(0, MAX_BASE_LENGTH)
    .trim();

  return `${cleaned === '' ? 'sheet' : cleaned}.json`;
}

export function downloadJson(fileName: string, body: string): void {
  const blob = new Blob([body], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  link.rel = 'noopener';
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 0);
}
