import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { message } from '../l10n/strings';
import { HelpPanel } from '../sheet/sheet_help';

describe('the help panel copy', () => {
  it('Happy path: the generic sheet keeps the boxed line that names hit points, slots and conditions', () => {
    render(<HelpPanel boxed onDismiss={vi.fn()} />);

    expect(screen.getByText(message('sheet.helpBoxed'))).toBeInTheDocument();
  });

  it('Happy path: a preset can bring its own boxed line', () => {
    render(<HelpPanel boxed boxedCopy="sheet.helpBoxedPreset" onDismiss={vi.fn()} />);

    expect(screen.getByText(message('sheet.helpBoxedPreset'))).toBeInTheDocument();
    expect(screen.queryByText(message('sheet.helpBoxed'))).toBeNull();
  });
});
