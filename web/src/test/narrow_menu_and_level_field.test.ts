import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

function css(path: string): string {
  return readFileSync(resolve(process.cwd(), 'src/sheet', path), 'utf8').replace(/\s+/g, ' ');
}

describe('More menu on narrow phones (LGN-667)', () => {
  const menu = css('../ui/sheet_more_menu.css');
  const narrow = menu.slice(menu.indexOf('@media (max-width: 23.99rem)'));

  it('Edge: the sheet header menu opens from the right edge of its button', () => {
    expect(narrow).toContain(
      '.lg-sheet__header-actions .lg-sheet__more-menu { right: 0; left: auto; }',
    );
  });

  it('Edge: the menu outside the sheet header keeps opening from the left edge', () => {
    expect(narrow).toContain(' .lg-sheet__more-menu { right: auto; left: 0; }');
  });
});

describe('Level field in the progress strip (LGN-664)', () => {
  it('Edge: a steppable field is wider than its three control-sized buttons', () => {
    expect(css('preset/compose/compose.css')).toContain(
      '.lg-compose-fields--bare .lg-compose-fields__control > :has(.lg-field--steppable) { flex-basis: calc(4 * var(--lg-size-control) + var(--lg-space-8)); }',
    );
  });
});
