import { describe, expect, it } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import type { SheetKind } from '../api/models/plan';
import { CONCEPT_MAX_LENGTH, conceptState } from '../generate/generation_flow';
import { ConceptFields, conceptSuggestions } from '../generate/concept_fields';
import { conceptField, renderGenerate, VALID_CONCEPT } from './generate_fixtures';

const ROW_NAME = 'Suggested concepts';

async function openCharacter() {
  renderGenerate({});
  await screen.findByLabelText('Describe your character');
}

function counter() {
  return screen.getByTestId('generate-concept-count');
}

describe('concept suggestions (LGN-676)', () => {
  it('Happy path: a character concept offers four labelled suggestions in a group', async () => {
    await openCharacter();

    const group = screen.getByRole('group', { name: ROW_NAME });
    expect(group.querySelectorAll('button')).toHaveLength(4);
    expect(screen.getByRole('button', { name: 'Ranger of a cold pass' })).toBeInTheDocument();
    expect(screen.getByText('Try:')).toBeInTheDocument();
  });

  it('Happy path: clicking a suggestion in an empty field fills the full text and focuses the field', async () => {
    await openCharacter();
    const text = conceptSuggestionText('Disgraced knight');

    fireEvent.click(screen.getByRole('button', { name: 'Disgraced knight' }));

    expect(conceptField()).toHaveValue(text);
    expect(document.activeElement).toBe(conceptField());
    expect(screen.queryByText('Replace what you wrote?')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Generate' })).not.toHaveAttribute(
      'aria-disabled',
      'true',
    );
  });

  it('Edge: whitespace-only text is replaced without asking', async () => {
    await openCharacter();
    fireEvent.change(conceptField(), { target: { value: '     ' } });

    fireEvent.click(screen.getByRole('button', { name: 'Curious young wizard' }));

    expect(conceptField()).toHaveValue(conceptSuggestionText('Curious young wizard'));
    expect(screen.queryByText('Replace what you wrote?')).not.toBeInTheDocument();
  });

  it('Edge: text still equal to another suggestion is replaced without asking', async () => {
    await openCharacter();
    fireEvent.click(screen.getByRole('button', { name: 'Ranger of a cold pass' }));

    fireEvent.click(screen.getByRole('button', { name: 'Curious young wizard' }));

    expect(conceptField()).toHaveValue(conceptSuggestionText('Curious young wizard'));
    expect(screen.queryByText('Replace what you wrote?')).not.toBeInTheDocument();
  });

  it('Edge: typed text is kept until the author confirms the replacement', async () => {
    await openCharacter();
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });

    fireEvent.click(screen.getByRole('button', { name: 'Disgraced knight' }));

    expect(conceptField()).toHaveValue(VALID_CONCEPT);
    expect(screen.getByText('Replace what you wrote?')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Replace' })).toHaveClass('lg-button--secondary');
    expect(screen.getByRole('button', { name: 'Replace' })).not.toHaveClass('lg-button--primary');
    expect(screen.getByRole('button', { name: 'Generate' })).toHaveClass('lg-button--primary');
    expect(screen.getByRole('button', { name: 'Keep mine' })).toBeInTheDocument();
  });

  it('Happy path: Replace puts the suggestion in and returns focus to the field', async () => {
    await openCharacter();
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    fireEvent.click(screen.getByRole('button', { name: 'Disgraced knight' }));

    fireEvent.click(screen.getByRole('button', { name: 'Replace' }));

    expect(conceptField()).toHaveValue(conceptSuggestionText('Disgraced knight'));
    expect(screen.queryByText('Replace what you wrote?')).not.toBeInTheDocument();
    expect(document.activeElement).toBe(conceptField());
  });

  it('Edge: Keep mine leaves the typed text and returns focus to the field', async () => {
    await openCharacter();
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
    fireEvent.click(screen.getByRole('button', { name: 'Disgraced knight' }));

    fireEvent.click(screen.getByRole('button', { name: 'Keep mine' }));

    expect(conceptField()).toHaveValue(VALID_CONCEPT);
    expect(screen.queryByText('Replace what you wrote?')).not.toBeInTheDocument();
    expect(document.activeElement).toBe(conceptField());
  });

  it('Edge: a kind without suggestions draws no row', () => {
    render(<ConceptFields kind={'template' as SheetKind} concept="" onConcept={() => undefined} />);

    expect(screen.queryByRole('group', { name: ROW_NAME })).not.toBeInTheDocument();
    expect(screen.queryByText('Try:')).not.toBeInTheDocument();
    expect(conceptSuggestions('template' as SheetKind)).toEqual([]);
  });

  it.each([
    { name: 'Edge: an empty concept shows 0 of 1000 and no error', text: '', shown: '0/1000' },
    { name: 'Edge: 9 characters shows 9/1000', text: '123456789', shown: '9/1000' },
    { name: 'Edge: 10 characters shows 10/1000', text: '1234567890', shown: '10/1000' },
    {
      name: 'Edge: 1000 characters shows 1000/1000 without an error',
      text: 'a'.repeat(CONCEPT_MAX_LENGTH),
      shown: '1000/1000',
    },
    {
      name: 'Edge: emoji count as one character each',
      text: '🐉'.repeat(10),
      shown: '10/1000',
    },
  ])('$name', async ({ text, shown }) => {
    await openCharacter();

    fireEvent.change(conceptField(), { target: { value: text } });

    expect(counter()).toHaveTextContent(shown);
    expect(conceptField()).toHaveAttribute('aria-invalid', 'false');
    expect(
      screen.queryByText('Keep the concept to 1000 characters or fewer.'),
    ).not.toBeInTheDocument();
  });

  it('Edge: the counter has an accessible text and is not a live region', async () => {
    await openCharacter();
    fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });

    expect(screen.getByText(`${VALID_CONCEPT.length} of 1000 characters`)).toBeInTheDocument();
    expect(counter()).not.toHaveAttribute('aria-live');
    expect(counter()).not.toHaveAttribute('role');
  });

  it('Edge: over the maximum shows the field error once and the danger tone', async () => {
    await openCharacter();

    fireEvent.change(conceptField(), { target: { value: 'a'.repeat(CONCEPT_MAX_LENGTH + 1) } });

    expect(screen.getAllByText('Keep the concept to 1000 characters or fewer.')).toHaveLength(1);
    expect(counter()).toHaveClass('lg-generate__counter--danger');
  });

  it('Edge: too short is explained once, as the disabled reason of Generate', async () => {
    await openCharacter();

    fireEvent.change(conceptField(), { target: { value: '123456789' } });

    expect(screen.getAllByText('Write at least 10 characters.')).toHaveLength(1);
    expect(screen.queryByText(/at least 10/)).toBeInTheDocument();
  });

  it('Happy path: every suggestion passes the concept bounds', () => {
    for (const kind of ['character', 'npc', 'enemy'] as const) {
      const suggestions = conceptSuggestions(kind);
      expect(suggestions.length).toBeGreaterThanOrEqual(3);
      for (const suggestion of suggestions) {
        expect(conceptState(suggestion.text)).toBe('ok');
        expect(suggestion.text).not.toMatch(/\b(CR|weak|strong|boss|legendary|level)\b/i);
      }
    }
  });
});

function conceptSuggestionText(label: string): string {
  const entry = (['character', 'npc', 'enemy'] as const)
    .flatMap((kind) => conceptSuggestions(kind))
    .find((suggestion) => suggestion.label === label);
  if (entry === undefined) {
    throw new Error(`no suggestion labelled ${label}`);
  }
  return entry.text;
}
