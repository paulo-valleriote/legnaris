import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { TabBar, TabPanel, nextTabIndex, type TabBarTab } from '../ui/tab_bar';

function panel(id: string): HTMLElement {
  const found = document.getElementById(`sheet-panel-${id}`);
  if (found === null) {
    throw new Error(`no panel ${id}`);
  }
  return found;
}

const TABS: TabBarTab[] = [
  { id: 'overview', label: 'Overview' },
  { id: 'actions', label: 'Actions', count: 2, countLabel: 'Checks, 2 recalculated' },
  { id: 'magic', label: 'Magic' },
];

function Harness({ onChange }: { readonly onChange?: (id: string) => void }) {
  const [active, setActive] = useState('overview');
  return (
    <>
      <TabBar
        label="Sheet sections"
        tabs={TABS}
        activeId={active}
        idPrefix="sheet"
        onSelect={(id) => {
          setActive(id);
          onChange?.(id);
        }}
      />
      {TABS.map((tab) => (
        <TabPanel key={tab.id} idPrefix="sheet" tabId={tab.id} active={active === tab.id}>
          <p>{`${tab.label} content`}</p>
        </TabPanel>
      ))}
    </>
  );
}

describe('the tab bar roles and wiring (LGN-658)', () => {
  it('Happy path: renders a tablist with one tab per item and one visible panel', () => {
    render(<Harness />);

    expect(screen.getByRole('tablist', { name: 'Sheet sections' })).toBeTruthy();
    expect(screen.getAllByRole('tab')).toHaveLength(3);
    expect(screen.getByRole('tabpanel', { name: 'Overview' })).toBeTruthy();
    expect(screen.getByRole('tabpanel', { name: 'Overview' }).hasAttribute('hidden')).toBe(false);
    expect(panel('magic').hasAttribute('hidden')).toBe(true);
  });

  it('Happy path: aria-selected and aria-controls point at the active tab and its panel', () => {
    render(<Harness />);

    const overview = screen.getByRole('tab', { name: 'Overview' });
    expect(overview.getAttribute('aria-selected')).toBe('true');
    expect(overview.getAttribute('aria-controls')).toBe('sheet-panel-overview');
    expect(document.getElementById('sheet-panel-overview')?.getAttribute('aria-labelledby')).toBe(
      'sheet-tab-overview',
    );
    expect(screen.getByRole('tab', { name: 'Magic' }).getAttribute('aria-selected')).toBe('false');
  });

  it('Happy path: a click selects the tab and shows its panel only', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    render(<Harness onChange={onChange} />);

    await user.click(screen.getByRole('tab', { name: 'Magic' }));

    expect(onChange).toHaveBeenCalledWith('magic');
    expect(screen.getByRole('tab', { name: 'Magic' }).getAttribute('aria-selected')).toBe('true');
    expect(panel('magic').hasAttribute('hidden')).toBe(false);
    expect(panel('overview').hasAttribute('hidden')).toBe(true);
  });
});

describe('keyboard focus between tabs (LGN-658)', () => {
  it('Happy path: ArrowRight and ArrowLeft move focus and selection, wrapping at the ends', async () => {
    const user = userEvent.setup();
    render(<Harness />);
    screen.getByRole('tab', { name: 'Overview' }).focus();

    await user.keyboard('{ArrowRight}');
    expect(document.activeElement).toBe(screen.getByRole('tab', { name: /Actions/ }));
    expect(screen.getByRole('tab', { name: /Actions/ }).getAttribute('aria-selected')).toBe('true');

    await user.keyboard('{ArrowLeft}{ArrowLeft}');
    expect(document.activeElement).toBe(screen.getByRole('tab', { name: 'Magic' }));
  });

  it('Edge: Home and End jump to the first and last tab', async () => {
    const user = userEvent.setup();
    render(<Harness />);
    screen.getByRole('tab', { name: 'Overview' }).focus();

    await user.keyboard('{End}');
    expect(document.activeElement).toBe(screen.getByRole('tab', { name: 'Magic' }));

    await user.keyboard('{Home}');
    expect(document.activeElement).toBe(screen.getByRole('tab', { name: 'Overview' }));
  });

  it('Edge: only the selected tab is in the tab order', () => {
    render(<Harness />);

    expect(screen.getByRole('tab', { name: 'Overview' }).tabIndex).toBe(0);
    expect(screen.getByRole('tab', { name: /^Actions/ }).tabIndex).toBe(-1);
    expect(screen.getByRole('tab', { name: 'Magic' }).tabIndex).toBe(-1);
  });

  it('Edge: other keys do nothing and keep the selection', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    render(<Harness onChange={onChange} />);
    screen.getByRole('tab', { name: 'Overview' }).focus();

    await user.keyboard('{ArrowDown}a');

    expect(onChange).not.toHaveBeenCalled();
    expect(screen.getByRole('tab', { name: 'Overview' }).getAttribute('aria-selected')).toBe(
      'true',
    );
  });

  it.each([
    [0, 3, 'ArrowRight', 1],
    [2, 3, 'ArrowRight', 0],
    [0, 3, 'ArrowLeft', 2],
    [1, 3, 'Home', 0],
    [1, 3, 'End', 2],
    [0, 0, 'ArrowRight', undefined],
    [0, 3, 'Enter', undefined],
  ])('Edge: from %i of %i, %s goes to %s', (current, count, key, expected) => {
    expect(nextTabIndex(current, count, key)).toBe(expected);
  });
});

describe('the count point (LGN-658)', () => {
  it('Happy path: a count above zero shows a number with an accessible phrase after the label', () => {
    render(<Harness />);

    const actions = screen.getByRole('tab', { name: 'Actions Checks, 2 recalculated' });
    expect(actions.textContent).toContain('2');
    expect(actions.querySelector('.lg-tab-bar__count')?.getAttribute('aria-hidden')).toBe('true');
  });

  it('Edge: a zero count shows no point at all', () => {
    render(
      <TabBar
        label="Counts"
        tabs={[{ id: 'a', label: 'A', count: 0, countLabel: 'Nothing to check' }]}
        activeId="a"
        idPrefix="c"
        onSelect={() => undefined}
      />,
    );

    expect(document.querySelector('.lg-tab-bar__count')).toBeNull();
  });

  it('Edge: a count without a phrase stays readable to assistive tech', () => {
    render(
      <TabBar
        label="Counts"
        tabs={[{ id: 'a', label: 'A', count: 3 }]}
        activeId="a"
        idPrefix="c"
        onSelect={() => undefined}
      />,
    );

    expect(document.querySelector('.lg-tab-bar__count')?.hasAttribute('aria-hidden')).toBe(false);
  });
});

describe('the tab bar styling stays within the rules (LGN-658)', () => {
  const here = path.dirname(fileURLToPath(import.meta.url));
  const css = readFileSync(path.resolve(here, '../ui/ui.css'), 'utf8');
  const block = css.slice(css.indexOf('.lg-tab-bar {'));

  it('Happy path: the tab bar draws no animation or transition, so reduced motion has nothing to stop', () => {
    expect(block).not.toMatch(/animation|transition/);
  });

  it('Happy path: touch targets use the full control size token', () => {
    expect(block).toMatch(/\.lg-tab-bar__tab \{[^}]*min-height:\s*var\(--lg-size-control\)/);
  });

  it('Error: the tab bar uses no literal colours or pixel values', () => {
    const rules = block.slice(0, block.indexOf('.lg-tab-bar__hidden'));
    expect(rules).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/);
    expect(rules).not.toMatch(/:\s*-?\d+px/);
  });
});

describe('the selected tab stays in view (LGN-661)', () => {
  it('Happy path: selecting a tab scrolls it into view inside the bar', () => {
    const scroll = vi.fn();
    const original = HTMLElement.prototype.scrollIntoView;
    HTMLElement.prototype.scrollIntoView = scroll;
    try {
      const { rerender } = render(
        <TabBar
          label="Sections"
          tabs={[
            { id: 'a', label: 'A' },
            { id: 'b', label: 'B' },
            { id: 'c', label: 'C' },
          ]}
          activeId="a"
          idPrefix="t"
          onSelect={() => undefined}
        />,
      );
      rerender(
        <TabBar
          label="Sections"
          tabs={[
            { id: 'a', label: 'A' },
            { id: 'b', label: 'B' },
            { id: 'c', label: 'C' },
          ]}
          activeId="c"
          idPrefix="t"
          onSelect={() => undefined}
        />,
      );
      expect(scroll).toHaveBeenLastCalledWith({ block: 'nearest', inline: 'nearest' });
      expect(scroll.mock.contexts.at(-1)).toBe(screen.getByRole('tab', { name: 'C' }));
    } finally {
      HTMLElement.prototype.scrollIntoView = original;
    }
  });

  it('Edge: an active id that is no tab scrolls nothing and does not throw', () => {
    const scroll = vi.fn();
    const original = HTMLElement.prototype.scrollIntoView;
    HTMLElement.prototype.scrollIntoView = scroll;
    try {
      render(
        <TabBar
          label="Sections"
          tabs={[{ id: 'a', label: 'A' }]}
          activeId="ghost"
          idPrefix="t"
          onSelect={() => undefined}
        />,
      );
      expect(scroll).not.toHaveBeenCalled();
    } finally {
      HTMLElement.prototype.scrollIntoView = original;
    }
  });
});

describe('the scroll cue on the tab bar (LGN-661)', () => {
  const tabs = [
    { id: 'a', label: 'A' },
    { id: 'b', label: 'B' },
    { id: 'c', label: 'C' },
  ];

  function measure(bar: HTMLElement, scrollWidth: number, clientWidth: number, scrollLeft: number) {
    Object.defineProperty(bar, 'scrollWidth', { configurable: true, value: scrollWidth });
    Object.defineProperty(bar, 'clientWidth', { configurable: true, value: clientWidth });
    Object.defineProperty(bar, 'scrollLeft', {
      configurable: true,
      writable: true,
      value: scrollLeft,
    });
  }

  it('Edge: no overflow, no cue', () => {
    render(
      <TabBar label="Sections" tabs={tabs} activeId="a" idPrefix="t" onSelect={() => undefined} />,
    );
    expect(screen.getByRole('tablist')).not.toHaveAttribute('data-more');
  });

  it('Happy path: tabs past the right edge show the cue, and it goes at the end', () => {
    render(
      <TabBar label="Sections" tabs={tabs} activeId="a" idPrefix="t" onSelect={() => undefined} />,
    );
    const bar = screen.getByRole('tablist');
    measure(bar, 500, 300, 0);
    bar.dispatchEvent(new Event('scroll'));
    expect(bar).toHaveAttribute('data-more', 'end');
    measure(bar, 500, 300, 200);
    bar.dispatchEvent(new Event('scroll'));
    expect(bar).not.toHaveAttribute('data-more');
  });

  it('Edge: a difference within the tolerance counts as the end', () => {
    render(
      <TabBar label="Sections" tabs={tabs} activeId="a" idPrefix="t" onSelect={() => undefined} />,
    );
    const bar = screen.getByRole('tablist');
    measure(bar, 500, 300, 199);
    bar.dispatchEvent(new Event('scroll'));
    expect(bar).not.toHaveAttribute('data-more');
  });

  it('Happy path: the cue does not block taps and draws no animation', () => {
    const here = path.dirname(fileURLToPath(import.meta.url));
    const css = readFileSync(path.resolve(here, '../ui/ui.css'), 'utf8');
    const rule = css.slice(css.indexOf('.lg-tab-bar::after {'), css.indexOf('.lg-tab-bar__hidden'));
    expect(rule).toMatch(/pointer-events:\s*none/);
    expect(rule).not.toMatch(/animation|transition/);
  });
});
