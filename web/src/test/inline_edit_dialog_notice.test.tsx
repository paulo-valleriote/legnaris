import { useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { InlineEdit } from '../sheet/inline_edit';

const NOTICE = 'Current hit points must be a number. The last value was kept.';

function Harness({ onRejected }: { readonly onRejected: (rejected: boolean) => void }) {
  const [value, setValue] = useState('24');
  const [rejected, setRejected] = useState(false);
  return (
    <>
      <InlineEdit
        label="Current hit points"
        value={value}
        inputMode="numeric"
        onCommit={setValue}
        onRejectedChange={(next) => {
          setRejected(next);
          onRejected(next);
        }}
      />
      {rejected ? (
        <p className="lg-field__error" role="alert">
          {NOTICE}
        </p>
      ) : null}
    </>
  );
}

describe('a lettered value in the narrow dialog', () => {
  let original: typeof window.matchMedia | undefined;

  beforeEach(() => {
    original = window.matchMedia;
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: true,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      onchange: null,
      dispatchEvent: vi.fn(),
    }));
  });

  afterEach(() => {
    window.matchMedia = original as typeof window.matchMedia;
  });

  it('Happy path: Tab from the field shows the notice once inside the dialog, and Cancel moves it to the readout once', async () => {
    const user = userEvent.setup();
    const onRejected = vi.fn();
    render(<Harness onRejected={onRejected} />);

    await user.click(screen.getByRole('button', { name: /Current hit points/ }));
    const input = screen.getByRole('textbox', { name: 'Current hit points' });
    await user.clear(input);
    await user.type(input, 'abc');
    await user.tab();

    expect(screen.getAllByRole('alert').filter((node) => node.textContent === NOTICE)).toHaveLength(
      1,
    );
    expect(onRejected).not.toHaveBeenCalledWith(true);

    await user.click(screen.getByRole('button', { name: 'Cancel' }));

    expect(onRejected).toHaveBeenLastCalledWith(true);
    expect(screen.getAllByRole('alert').filter((node) => node.textContent === NOTICE)).toHaveLength(
      1,
    );
  });
});
