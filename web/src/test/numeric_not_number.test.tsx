import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { FieldSchema } from '../api/models/template';
import { messageWith } from '../l10n/strings';
import { SheetFieldControl } from '../engine/field_control';
import { InlineEdit } from '../sheet/inline_edit';

const NUMBER_SCHEMA: FieldSchema = {
  type: 'number',
  label: 'Dexterity',
  isEditable: true,
  defaultValue: 0,
};

const NOT_NUMBER = messageWith('sheet.number.notNumber', { label: 'Dexterity' });

function Harness({ onEmit }: { readonly onEmit: (value: unknown) => void }) {
  const [value, setValue] = useState<unknown>(3);
  return (
    <SheetFieldControl
      path="stats.dexterity"
      schema={NUMBER_SCHEMA}
      value={value}
      onChanged={(next) => {
        onEmit(next);
        setValue(next);
      }}
    />
  );
}

describe('a numeric field that is not a number', () => {
  it('Error: letters show the copy and the last value comes back on leaving the field', async () => {
    const onEmit = vi.fn();
    render(<Harness onEmit={onEmit} />);
    const input = screen.getByRole('textbox', { name: 'Dexterity' });
    await userEvent.clear(input);
    await userEvent.type(input, 'abc');
    expect(screen.getByText(NOT_NUMBER)).toBeTruthy();
    expect(onEmit).not.toHaveBeenCalled();
    fireEvent.blur(input);
    expect((input as HTMLInputElement).value).toBe('3');
    expect(screen.getByText(NOT_NUMBER)).toBeTruthy();
    expect(onEmit).not.toHaveBeenCalled();
  });

  it('Edge: an empty field is kept while focused and never reports 0', async () => {
    const onEmit = vi.fn();
    render(<Harness onEmit={onEmit} />);
    const input = screen.getByRole('textbox', { name: 'Dexterity' });
    await userEvent.clear(input);
    expect(onEmit).not.toHaveBeenCalled();
    fireEvent.blur(input);
    expect((input as HTMLInputElement).value).toBe('3');
    expect(onEmit).not.toHaveBeenCalled();
    expect(screen.queryByText(NOT_NUMBER)).toBeNull();
  });

  it('Happy path: a number typed after letters clears the message and reports the value', async () => {
    const onEmit = vi.fn();
    render(<Harness onEmit={onEmit} />);
    const input = screen.getByRole('textbox', { name: 'Dexterity' });
    await userEvent.clear(input);
    await userEvent.type(input, 'x');
    await userEvent.clear(input);
    await userEvent.type(input, '7');
    expect(screen.queryByText(NOT_NUMBER)).toBeNull();
    expect(onEmit).toHaveBeenLastCalledWith(7);
  });
});

describe('an inline numeric edit', () => {
  it('Edge: an empty or lettered draft is not committed and the notice names the field', async () => {
    const onCommit = vi.fn();
    render(
      <InlineEdit
        value="4"
        label="Ranged"
        path="weapons.ranged.skill"
        inputMode="numeric"
        onCommit={onCommit}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: /Ranged/ }));
    const input = screen.getByRole('textbox', { name: 'Ranged' });
    await userEvent.clear(input);
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(onCommit).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('button', { name: /Ranged/ }));
    const again = screen.getByRole('textbox', { name: 'Ranged' });
    await userEvent.clear(again);
    await userEvent.type(again, 'abc');
    fireEvent.keyDown(again, { key: 'Enter' });
    expect(onCommit).not.toHaveBeenCalled();
    expect(
      screen.getByText(messageWith('sheet.number.notNumber', { label: 'Ranged' })),
    ).toBeTruthy();
  });

  it('Happy path: a number is committed as typed', async () => {
    const onCommit = vi.fn();
    render(
      <InlineEdit
        value="4"
        label="Ranged"
        path="weapons.ranged.skill"
        inputMode="numeric"
        onCommit={onCommit}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: /Ranged/ }));
    const input = screen.getByRole('textbox', { name: 'Ranged' });
    await userEvent.clear(input);
    await userEvent.type(input, '12');
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(onCommit).toHaveBeenCalledWith('12');
  });
});
