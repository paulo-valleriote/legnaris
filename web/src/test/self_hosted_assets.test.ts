import { existsSync, readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const here = path.dirname(fileURLToPath(import.meta.url));
const webRoot = path.resolve(here, '../..');
const themeDir = path.resolve(here, '../theme');
const fontDir = path.resolve(webRoot, 'public/fonts/geist');
const displayFontDir = path.resolve(webRoot, 'public/fonts/bricolage');

function read(relative: string): string {
  const file = path.resolve(webRoot, relative);
  return existsSync(file) ? readFileSync(file, 'utf8') : '';
}

const fontsCss = () => read('src/theme/fonts.css');
const tokensCss = () => read('src/theme/tokens.css');
const indexHtml = () => read('index.html');

function fontFaceBlocks(css: string): string[] {
  return [...css.matchAll(/@font-face\s*\{([\s\S]*?)\}/g)].map((match) => match[1]);
}

function isThirdPartyUrl(url: string): boolean {
  return /^(?:https?:)?\/\//i.test(url.trim().replace(/^['"]|['"]$/g, ''));
}

function thirdPartyFontUrls(css: string): string[] {
  const urls: string[] = [];
  for (const block of fontFaceBlocks(css)) {
    for (const match of block.matchAll(/url\(\s*(['"]?)([^'")]+)\1\s*\)/g)) {
      if (isThirdPartyUrl(match[2])) {
        urls.push(match[2]);
      }
    }
  }
  return urls;
}

function hasCommittedLicense(dir: string): boolean {
  if (!existsSync(dir)) {
    return false;
  }
  return readdirSync(dir).some((name) => /license/i.test(name));
}

function themeFiles(): string[] {
  if (!existsSync(themeDir)) {
    return [];
  }
  return readdirSync(themeDir)
    .filter((name) => name.endsWith('.css'))
    .map((name) => path.join(themeDir, name));
}

describe('self-hosted font assets', () => {
  it('Edge: a @font-face with a third-party url() is flagged', () => {
    const bad =
      "@font-face { font-family: 'Geist'; src: url('https://cdn.example.com/Geist.woff2') format('woff2'); }";
    expect(thirdPartyFontUrls(bad)).toEqual(['https://cdn.example.com/Geist.woff2']);
  });

  it('Edge: a font directory without a license is reported missing', () => {
    expect(hasCommittedLicense(path.resolve(here, '__no_such_font_dir__'))).toBe(false);
  });

  it('Edge: fonts.css, when absent, declares no face and no third-party origin', () => {
    expect(thirdPartyFontUrls(read('src/theme/__no_such_fonts.css'))).toEqual([]);
  });

  it('Happy path: the font artifacts and their OFL licenses are committed beside each other', () => {
    expect(existsSync(path.join(fontDir, 'Geist-Variable.woff2'))).toBe(true);
    expect(hasCommittedLicense(fontDir)).toBe(true);
    expect(existsSync(path.join(displayFontDir, 'bricolage-grotesque-800-latin.woff2'))).toBe(true);
    expect(existsSync(path.join(displayFontDir, 'bricolage-grotesque-800-latin-ext.woff2'))).toBe(
      true,
    );
    expect(hasCommittedLicense(displayFontDir)).toBe(true);
  });

  it('Happy path: fonts.css declares the self-hosted body face with swap', () => {
    const blocks = fontFaceBlocks(fontsCss());
    const geist = blocks.find((block) => block.includes("font-family: 'Geist'")) ?? '';
    expect(blocks).toHaveLength(3);
    expect(geist).toContain("url('/fonts/geist/Geist-Variable.woff2')");
    expect(geist).toContain("format('woff2')");
    expect(geist).toMatch(/font-weight:\s*100\s+900/);
    expect(geist).toMatch(/font-display:\s*swap/);
    expect(thirdPartyFontUrls(fontsCss())).toEqual([]);
  });

  it('Happy path: fonts.css declares the display family in two unicode ranges with swap', () => {
    const display = fontFaceBlocks(fontsCss()).filter((block) =>
      block.includes("font-family: 'Bricolage Grotesque'"),
    );
    expect(display).toHaveLength(2);
    expect(display[0]).toContain("url('/fonts/bricolage/bricolage-grotesque-800-latin.woff2')");
    expect(display[0]).toContain('unicode-range');
    expect(display[0]).toContain('U+0000-00FF');
    expect(display[1]).toContain("url('/fonts/bricolage/bricolage-grotesque-800-latin-ext.woff2')");
    expect(display[1]).toContain('U+0100-02BA');
    for (const block of display) {
      expect(block).toContain("format('woff2')");
      expect(block).toMatch(/font-weight:\s*800/);
      expect(block).toMatch(/font-display:\s*swap/);
    }
  });

  it('Happy path: index.html preloads both same-origin families for the first paint', () => {
    const preloads = [...indexHtml().matchAll(/<link[^>]*rel="preload"[^>]*>/gi)].map(
      (match) => match[0],
    );
    expect(preloads.length).toBeGreaterThanOrEqual(2);
    for (const preload of preloads) {
      expect(preload).toContain('as="font"');
      expect(preload).toContain('type="font/woff2"');
      expect(preload).toContain('crossorigin');
    }
    const hrefs = preloads.join('\n');
    expect(hrefs).toContain('/fonts/geist/Geist-Variable.woff2');
    expect(hrefs).toContain('/fonts/bricolage/bricolage-grotesque-800-latin.woff2');
  });

  it('Happy path: --lg-font-family leads with the vendored family and keeps a system fallback', () => {
    const value =
      tokensCss()
        .match(/--lg-font-family\s*:\s*([^;]+);/)?.[1]
        ?.trim() ?? '';
    expect(value.startsWith("'Geist'")).toBe(true);
    expect(value).toContain('system-ui');
  });

  it('Happy path: --lg-font-family-display leads with the display family and falls back to body', () => {
    const value =
      tokensCss()
        .match(/--lg-font-family-display\s*:\s*([^;]+);/)?.[1]
        ?.trim() ?? '';
    expect(value.startsWith("'Bricolage Grotesque'")).toBe(true);
    expect(value).toContain('var(--lg-font-family)');
  });

  it('Edge: no theme source or index.html loads a third-party font, style or script', () => {
    for (const file of [...themeFiles(), path.resolve(webRoot, 'index.html')]) {
      const text = readFileSync(file, 'utf8');
      for (const match of text.matchAll(/\b(?:src|href)\s*=\s*"([^"]+)"/gi)) {
        expect(isThirdPartyUrl(match[1])).toBe(false);
      }
      for (const match of text.matchAll(/url\(\s*(['"]?)([^'")]+)\1\s*\)/g)) {
        expect(isThirdPartyUrl(match[2])).toBe(false);
      }
    }
  });
});
