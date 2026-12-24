import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import { renderApp } from './render';

describe('shell keyboard access', () => {
  it('Happy path: the first control is the workspace mark, then the root links', async () => {
    const user = userEvent.setup();
    renderApp('/');

    await user.tab();
    expect(screen.getByRole('button', { name: message('nav.markMenu') })).toHaveFocus();

    await user.tab();
    expect(screen.getByRole('link', { name: message('nav.sheets') })).toHaveFocus();
  });

  it('Happy path: the sign-out control is reachable from the open name menu', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.tab();
    await user.tab();
    await user.tab();
    await user.tab();
    expect(document.querySelector('.lg-trail__name')).toHaveFocus();
    await user.keyboard('{Enter}');
    const control = screen.getByRole('button', { name: message('nav.logout') });

    let reached = false;
    for (let step = 0; step < 6 && !reached; step += 1) {
      await user.tab();
      reached = document.activeElement === control;
    }

    expect(reached).toBe(true);
  });

  it('Edge: tabbing past the last control does not trap focus in the shell', async () => {
    const user = userEvent.setup();
    renderApp('/');
    const link = screen.getByRole('link', { name: message('nav.sheets') });

    await user.tab();
    await user.tab();
    expect(link).toHaveFocus();

    await user.tab();
    expect(link).not.toHaveFocus();
  });

  it('Edge: the not-found screen keeps its link reachable by keyboard', async () => {
    const user = userEvent.setup();
    renderApp('/unknown');

    const link = screen.getByRole('link', { name: /Return to the workspace/i });
    for (let step = 0; step < 10 && !link.matches(':focus'); step += 1) {
      await user.tab();
    }

    expect(link).toHaveFocus();
  });
});
