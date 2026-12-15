import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import type { FieldSchema } from '../api/models/template';
import { SheetFieldControl } from '../engine/field_control';

const SCHEMA: FieldSchema = {
  type: 'number',
  label: 'Experience points',
  isEditable: true,
  defaultValue: 0,
};

function Lone({ labelId }: { readonly labelId?: string }) {
  const [value, setValue] = useState<unknown>(355000);
  return (
    <SheetFieldControl
      path="identity.xp"
      schema={SCHEMA}
      value={value}
      labelId={labelId}
      onChanged={setValue}
    />
  );
}

describe('the numeric steppers in a lone row', () => {
  it('Happy path: the sign, minus and plus buttons sit inside the steppable field box', () => {
    const { container } = render(<Lone labelId="xp-label" />);
    const wrapper = container.querySelector('.lg-field--numeric-wrapper');
    expect(wrapper).not.toBeNull();
    expect(wrapper).toHaveClass('lg-field--steppable');
    const buttons = Array.from(wrapper?.querySelectorAll('button') ?? []).map((button) =>
      button.getAttribute('aria-label'),
    );
    expect(buttons).toEqual([
      'Toggle sign of Experience points',
      'Decrease Experience points',
      'Increase Experience points',
    ]);
    expect(screen.getByRole('textbox', { name: 'Experience points' })).toHaveValue('355000');
  });

  it('Edge: a table cell gets the sign toggle only, never the steppers', () => {
    const { container } = render(<Lone />);
    const wrapper = container.querySelector('.lg-field--numeric-wrapper');
    expect(wrapper).not.toHaveClass('lg-field--steppable');
    expect(wrapper?.querySelector('.lg-field__step')).toBeNull();
    expect(wrapper?.querySelector('.lg-field__sign')).not.toBeNull();
  });
});
