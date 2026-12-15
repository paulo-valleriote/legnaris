import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { InlineEdit } from '../sheet/inline_edit';

function Harness({ onRejected }: { readonly onRejected: (rejected: boolean) => void }) {
  const [value, setValue] = useState('24');
  return (
    <>
      <InlineEdit
        label="Current hit points"
        value={value}
        inputMode="numeric"
        onCommit={setValue}
        onRejectedChange={onRejected}
      />
      <p>{`stored ${value}`}</p>
    </>
  );
}

describe('an inline numeric edit that cannot be read', () => {
  it('Happy path: a lettered value reports the rejection to its parent and keeps the stored value', async () => {
    const user = userEvent.setup();
    const onRejected = vi.fn();
    render(<Harness onRejected={onRejected} />);

    await user.click(screen.getByRole('button', { name: /Current hit points/ }));
    const input = screen.getByRole('textbox', { name: 'Current hit points' });
    await user.clear(input);
    await user.type(input, 'abc{Enter}');

    expect(onRejected).toHaveBeenLastCalledWith(true);
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByText('stored 24')).toBeInTheDocument();
  });

  it('Edge: starting a new edit clears the rejection for the parent', async () => {
    const user = userEvent.setup();
    const onRejected = vi.fn();
    render(<Harness onRejected={onRejected} />);

    await user.click(screen.getByRole('button', { name: /Current hit points/ }));
    const input = screen.getByRole('textbox', { name: 'Current hit points' });
    await user.clear(input);
    await user.type(input, 'abc{Enter}');
    await user.click(screen.getByRole('button', { name: /Current hit points/ }));

    expect(onRejected).toHaveBeenLastCalledWith(false);
  });

  it('Edge: discarding a lettered value with Escape also reports the rejection once', async () => {
    const user = userEvent.setup();
    const onRejected = vi.fn();
    render(<Harness onRejected={onRejected} />);

    await user.click(screen.getByRole('button', { name: /Current hit points/ }));
    const input = screen.getByRole('textbox', { name: 'Current hit points' });
    await user.clear(input);
    await user.type(input, 'abc{Escape}');

    expect(onRejected).toHaveBeenCalledWith(true);
    expect(onRejected.mock.calls.filter(([value]) => value === true)).toHaveLength(1);
    expect(screen.getByText('stored 24')).toBeInTheDocument();
  });
});
