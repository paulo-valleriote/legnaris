import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { FieldSchema } from '../api/models/template';
import { SheetFieldControl } from '../engine/field_control';

const SCHEMA: FieldSchema = {
  type: 'number',
  label: 'Dexterity',
  isEditable: true,
  defaultValue: 10,
  min: 1,
  max: 30,
};

function StoredOutOfRange() {
  const [value, setValue] = useState<unknown>(40);
  return (
    <SheetFieldControl path="stats.dexterity" schema={SCHEMA} value={value} onChanged={setValue} />
  );
}

function Harness() {
  const [value, setValue] = useState<unknown>(10);
  return (
    <SheetFieldControl path="stats.dexterity" schema={SCHEMA} value={value} onChanged={setValue} />
  );
}

describe('a numeric field with template bounds', () => {
  it('Happy path: a value inside the range carries no error', () => {
    render(<Harness />);

    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByRole('textbox', { name: 'Dexterity' })).not.toHaveAttribute('aria-invalid');
  });

  it('Edge: a value above the maximum shows the error and marks the input', async () => {
    const user = userEvent.setup();
    render(<Harness />);

    const input = screen.getByRole('textbox', { name: 'Dexterity' });
    await user.clear(input);
    await user.type(input, '31');

    expect(screen.getByRole('alert')).toHaveTextContent('Dexterity must be between 1 and 30.');
    expect(input).toHaveAttribute('aria-invalid', 'true');
  });

  it('Edge: a value below the minimum shows the error, and fixing it clears it', async () => {
    const user = userEvent.setup();
    render(<Harness />);

    const input = screen.getByRole('textbox', { name: 'Dexterity' });
    await user.clear(input);
    await user.type(input, '0');
    expect(screen.getByRole('alert')).toHaveTextContent('Dexterity must be between 1 and 30.');

    await user.clear(input);
    await user.type(input, '30');

    expect(screen.queryByRole('alert')).toBeNull();
    expect(input).not.toHaveAttribute('aria-invalid');
  });

  it('Edge: a stored value already outside the new bounds shows no error until the user edits it', async () => {
    const user = userEvent.setup();
    render(<StoredOutOfRange />);

    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByRole('textbox', { name: 'Dexterity' })).toHaveValue('40');

    const input = screen.getByRole('textbox', { name: 'Dexterity' });
    await user.clear(input);
    await user.type(input, '41');

    expect(screen.getByRole('alert')).toHaveTextContent('Dexterity must be between 1 and 30.');
  });
});
