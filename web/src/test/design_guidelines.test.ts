import { existsSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const here = path.dirname(fileURLToPath(import.meta.url));
const webRoot = path.resolve(here, '../..');
const designPath = path.resolve(webRoot, '..', 'DESIGN.md');
const agentsPath = path.resolve(webRoot, 'AGENTS.md');

function read(file: string): string {
  return existsSync(file) ? readFileSync(file, 'utf8') : '';
}

const MANDATORY_SECTIONS = [
  'Principles',
  'Token architecture',
  'Colour',
  'Typography',
  'Spacing and layout',
  'Radius, border and elevation',
  'Motion',
  'Component specifications',
  'Accessibility',
  'Security posture',
  'Per-screen patterns',
  'Enforcement',
  'Anti-patterns',
] as const;

function sectionHeadings(markdown: string): string[] {
  return [...markdown.matchAll(/^##\s+(.+?)\s*$/gm)].map((match) => match[1].toLowerCase());
}

function missingSections(markdown: string, sections: readonly string[]): string[] {
  const headings = sectionHeadings(markdown);
  return sections.filter(
    (section) =>
      !headings.some(
        (heading) =>
          heading === section.toLowerCase() || heading.startsWith(`${section.toLowerCase()}`),
      ),
  );
}

function restatedTokenRows(markdown: string): string[] {
  return markdown
    .split('\n')
    .filter(
      (line) => /^\s*\|/.test(line) && /--lg-/.test(line) && /(\d+px|#[0-9a-fA-F]{3,8})/.test(line),
    );
}

describe('design guidelines', () => {
  it('Edge: a design document missing a mandatory section is reported', () => {
    expect(missingSections('## Principles\n\nText.\n', MANDATORY_SECTIONS)).toContain('Colour');
  });

  it('Edge: a developer-rules document restating a token value table is reported', () => {
    const restating =
      '| Type scale | `--lg-type-12` (12px) |\n| Radius | `--lg-radius-sm` (4px) |\n';

    expect(restatedTokenRows(restating)).toHaveLength(2);
  });

  it('Happy path: DESIGN.md carries every mandatory section', () => {
    expect(missingSections(read(designPath), MANDATORY_SECTIONS)).toEqual([]);
  });

  it('Happy path: every file DESIGN.md points to exists and has content', () => {
    const targets = [...read(designPath).matchAll(/\]\((docs\/design\/[^)#]+\.md)\)/g)].map(
      (match) => match[1],
    );

    expect(targets.length).toBeGreaterThan(0);
    expect(
      targets.filter((target) => read(path.resolve(webRoot, '..', target)).trim() === ''),
    ).toEqual([]);
  });

  it('Happy path: a section that moved keeps its heading in the file it points to', () => {
    const lost = read(designPath)
      .split(/^(?=## )/m)
      .filter((section) => section.startsWith('## '))
      .filter((section) => {
        const heading = section.split('\n', 1)[0];
        const targets = [...section.matchAll(/\]\((docs\/design\/[^)#]+\.md)\)/g)];
        return (
          targets.length > 0 &&
          !targets.some((match) =>
            read(path.resolve(webRoot, '..', match[1]))
              .split('\n')
              .includes(heading),
          )
        );
      });

    expect(lost.map((section) => section.split('\n', 1)[0])).toEqual([]);
  });

  it('Happy path: AGENTS.md points to DESIGN.md', () => {
    expect(read(agentsPath)).toContain('DESIGN.md');
  });

  it('Happy path: the shared layer is sanctioned in DESIGN.md and AGENTS.md', () => {
    const design = read(designPath);
    const agents = read(agentsPath);
    expect(design).toContain('src/ui/');
    expect(agents).toContain('src/ui/');
    expect(design).toContain('lg-<block>');
  });

  it('Edge: the developer-rules document restates no visual token value', () => {
    const agents = read(agentsPath);

    expect(agents.length).toBeGreaterThan(0);
    expect(restatedTokenRows(agents)).toEqual([]);
  });
});
