const EXTENDED = /filename\*\s*=\s*([^;]+)/i;
const PLAIN = /filename\s*=\s*("(?:[^"\\]|\\.)*"|[^;]+)/i;
const EXTENDED_FORMAT = /^([\w!#$&+\-.^`|~]+)'[^']*'(.*)$/;

function unquote(raw: string): string {
  const value = raw.trim();

  if (value.length >= 2 && value.startsWith('"') && value.endsWith('"')) {
    return value.slice(1, -1).replace(/\\(.)/g, '$1');
  }

  return value;
}

function safeName(value: string): string | undefined {
  const name = value.split(/[\\/]/).pop()?.trim() ?? '';

  if (name === '' || name === '.' || name === '..') {
    return undefined;
  }

  const cleaned = name
    .split('')
    .map((char) => (char.charCodeAt(0) < 32 || char.charCodeAt(0) === 127 ? '-' : char))
    .join('');

  return cleaned === '' ? undefined : cleaned;
}

export function exportFileNameFromDisposition(header: string | undefined): string | undefined {
  if (header === undefined || header.trim() === '') {
    return undefined;
  }

  const extended = EXTENDED.exec(header);

  if (extended !== null && extended[1] !== undefined) {
    const raw = unquote(extended[1]);
    const format = EXTENDED_FORMAT.exec(raw);
    let encoded = format?.[2] ?? raw;

    if (format === null) {
      encoded = raw;
    }

    try {
      encoded = decodeURIComponent(encoded);
    } catch {
      return undefined;
    }

    return safeName(encoded);
  }

  const plain = PLAIN.exec(header);

  if (plain === null || plain[1] === undefined) {
    return undefined;
  }

  return safeName(unquote(plain[1]));
}
