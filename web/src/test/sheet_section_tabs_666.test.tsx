import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {
  SECTION_TAB_PREFIX,
  SectionIndex,
  SectionPanels,
  type SectionLink,
} from '../sheet/section_index';

afterEach(() => {
  cleanup();
});

const LINKS: readonly SectionLink[] = [
  { key: 'identity', label: 'Identity' },
  { key: 'stats', label: 'Stats', changed: 2 },
  { key: 'skills', label: 'Skills' },
];

function renderIndex(overrides: Partial<Parameters<typeof SectionIndex>[0]> = {}) {
  const props = {
    links: LINKS,
    activeKey: 'identity',
    onSelect: vi.fn(),
    onlyPinned: false,
    pinnedCount: 0,
    onSetOnlyPinned: vi.fn(),
    onEditPins: vi.fn(),
    ...overrides,
  };
  render(<SectionIndex {...props} />);
  return props;
}

describe('section tab bar (LGN-666)', () => {
  it('Happy path: one tab per Section, in the order given', () => {
    renderIndex();

    const tabs = screen.getAllByRole('tab');
    expect(tabs).toHaveLength(3);
    expect(tabs[0]).toHaveTextContent('Identity');
    expect(tabs[1]).toHaveTextContent('Stats');
    expect(tabs[2]).toHaveTextContent('Skills');
  });

  it('Happy path: the active Section is the selected tab, the others are not', () => {
    renderIndex({ activeKey: 'stats' });

    expect(screen.getByRole('tab', { name: /Stats/ })).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('tab', { name: /Identity/ })).toHaveAttribute('aria-selected', 'false');
  });

  it('Happy path: a tab names the count of recalculated Rows', () => {
    renderIndex();

    expect(screen.getByRole('tab', { name: /2 recalculated/ })).toBeInTheDocument();
  });

  it('Happy path: clicking a tab selects its Section', async () => {
    const props = renderIndex();

    await userEvent.click(screen.getByRole('tab', { name: /Skills/ }));

    expect(props.onSelect).toHaveBeenCalledWith('skills');
  });

  it('Edge: a tab controls the panel of its Section, under the shared prefix', () => {
    renderIndex();

    const tab = screen.getByRole('tab', { name: /Identity/ });
    expect(tab.getAttribute('aria-controls')).toContain(SECTION_TAB_PREFIX);
  });

  it('Edge: one Section draws no tab bar', () => {
    renderIndex({ links: [{ key: 'only', label: 'Only' }], activeKey: 'only' });

    expect(screen.queryByRole('tablist')).toBeNull();
  });

  it('Edge: no Section draws no tab bar and keeps the filter', () => {
    renderIndex({ links: [], activeKey: undefined });

    expect(screen.queryByRole('tablist')).toBeNull();
    expect(screen.getByRole('button', { name: /Pinned only/ })).toBeInTheDocument();
  });

  it('Happy path: the pinned filter toggles on and asks for the opposite state', async () => {
    const props = renderIndex({ onlyPinned: false });

    await userEvent.click(screen.getByRole('button', { name: /Pinned only/ }));

    expect(props.onSetOnlyPinned).toHaveBeenCalledWith(true);
  });

  it('Edge: with the filter on and no pinned Row, Edit pins is not offered', () => {
    renderIndex({ onlyPinned: true, pinnedCount: 0 });

    expect(screen.queryByRole('button', { name: /Edit pins/ })).toBeNull();
  });

  it('Happy path: with the filter on and pinned Rows, Edit pins calls its handler', async () => {
    const props = renderIndex({ onlyPinned: true, pinnedCount: 2 });

    await userEvent.click(screen.getByRole('button', { name: /Edit pins/ }));

    expect(props.onEditPins).toHaveBeenCalledTimes(1);
  });
});

describe('section panels (LGN-666)', () => {
  it('Happy path: only the active Section renders its children', () => {
    render(
      <SectionPanels enabled links={LINKS} activeKey="stats">
        <p>Stats body</p>
      </SectionPanels>,
    );

    expect(screen.getByText('Stats body')).toBeInTheDocument();
    expect(screen.getAllByRole('tabpanel', { hidden: true })).toHaveLength(3);
    expect(screen.getAllByRole('tabpanel', { hidden: true }).filter((p) => !p.hidden)).toHaveLength(
      1,
    );
  });

  it('Edge: a disabled tab set (Arrange) renders children with no panels', () => {
    render(
      <SectionPanels enabled={false} links={LINKS} activeKey="stats">
        <p>Everything</p>
      </SectionPanels>,
    );

    expect(screen.getByText('Everything')).toBeInTheDocument();
    expect(screen.queryByRole('tabpanel', { hidden: true })).toBeNull();
  });

  it('Edge: no Section renders children directly', () => {
    render(
      <SectionPanels enabled links={[]} activeKey={undefined}>
        <p>Plain</p>
      </SectionPanels>,
    );

    expect(screen.getByText('Plain')).toBeInTheDocument();
  });
});
