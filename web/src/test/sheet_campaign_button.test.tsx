import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, useLocation } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { SheetCampaign } from '../api/models/sheet_campaign';
import { SheetCampaignButton } from '../sheet/sheet_campaign_button';

interface QueryState {
  readonly data: SheetCampaign[] | undefined;
  readonly isPending: boolean;
  readonly isError: boolean;
}

let state: QueryState;

vi.mock('../sheet/use_sheet_campaigns', () => ({
  useSheetCampaigns: () => state,
}));

function Location() {
  const location = useLocation();
  return <p data-testid="path">{location.pathname}</p>;
}

function renderButton() {
  return render(
    <MemoryRouter initialEntries={['/sheets/s1']}>
      <SheetCampaignButton sheetId="s1" />
      <Location />
    </MemoryRouter>,
  );
}

function ready(data: SheetCampaign[]): QueryState {
  return { data, isPending: false, isError: false };
}

beforeEach(() => {
  state = { data: undefined, isPending: true, isError: false };
});

describe('the sheet campaign button (LGN-529)', () => {
  it('Happy path: one campaign opens it directly', async () => {
    const user = userEvent.setup();
    state = ready([{ id: 'c1', name: 'Ember Coast', role: 'gm' }]);
    renderButton();

    await user.click(screen.getByRole('button', { name: 'Open campaign' }));

    expect(screen.getByTestId('path')).toHaveTextContent('/campaigns/c1');
  });

  it('Happy path: two campaigns open a choice with name and role', async () => {
    const user = userEvent.setup();
    state = ready([
      { id: 'c1', name: 'Ember Coast', role: 'gm' },
      { id: 'c2', name: 'Salt Road', role: 'player' },
    ]);
    renderButton();

    await user.click(screen.getByRole('button', { name: 'Open campaign' }));

    expect(screen.getByRole('dialog', { name: 'Choose a campaign' })).toBeInTheDocument();
    expect(screen.getByText('Ember Coast')).toBeInTheDocument();
    expect(screen.getByText('Salt Road')).toBeInTheDocument();
    expect(screen.getByText('Game master')).toBeInTheDocument();
    expect(screen.getByText('Player')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Salt Road/ }));

    expect(screen.getByTestId('path')).toHaveTextContent('/campaigns/c2');
  });

  it('Edge: Escape closes the choice and returns focus to the button', async () => {
    const user = userEvent.setup();
    state = ready([
      { id: 'c1', name: 'Ember Coast', role: 'gm' },
      { id: 'c2', name: 'Salt Road', role: 'player' },
    ]);
    renderButton();
    const button = screen.getByRole('button', { name: 'Open campaign' });

    await user.click(button);
    expect(screen.getByRole('dialog', { name: 'Choose a campaign' })).toBeInTheDocument();

    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog', { name: 'Choose a campaign' })).not.toBeInTheDocument();
    expect(button).toHaveFocus();
  });

  it('Edge: a sheet with no campaign shows no button', () => {
    state = ready([]);
    renderButton();

    expect(screen.queryByRole('button', { name: 'Open campaign' })).not.toBeInTheDocument();
  });

  it('Edge: a hidden sheet (404) or a failed read shows no button', () => {
    state = { data: undefined, isPending: false, isError: true };
    renderButton();

    expect(screen.queryByRole('button', { name: 'Open campaign' })).not.toBeInTheDocument();
  });

  it('Edge: a read still in flight shows no button yet', () => {
    renderButton();

    expect(screen.queryByRole('button', { name: 'Open campaign' })).not.toBeInTheDocument();
  });
});
