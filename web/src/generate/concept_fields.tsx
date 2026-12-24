import { useRef, useState } from 'react';
import { SHEET_KINDS } from '../api/models/plan';
import type { SheetKind } from '../api/models/plan';
import { generationCopy, message, messageWith } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';
import { Button } from '../ui/button';
import { Field } from '../ui/field';
import { Notice } from '../ui/notice';
import { conceptLength, conceptState, trimConcept } from './generation_flow';

interface SuggestionKeys {
  readonly label: MessageKey;
  readonly text: MessageKey;
}

const SUGGESTION_KEYS: Partial<Record<SheetKind, readonly SuggestionKeys[]>> = {
  character: [
    {
      label: 'generate.suggestion.character.ranger.label',
      text: 'generate.suggestion.character.ranger.text',
    },
    {
      label: 'generate.suggestion.character.cleric.label',
      text: 'generate.suggestion.character.cleric.text',
    },
    {
      label: 'generate.suggestion.character.knight.label',
      text: 'generate.suggestion.character.knight.text',
    },
    {
      label: 'generate.suggestion.character.wizard.label',
      text: 'generate.suggestion.character.wizard.text',
    },
  ],
  npc: [
    {
      label: 'generate.suggestion.npc.innkeeper.label',
      text: 'generate.suggestion.npc.innkeeper.text',
    },
    { label: 'generate.suggestion.npc.bandit.label', text: 'generate.suggestion.npc.bandit.text' },
    { label: 'generate.suggestion.npc.mage.label', text: 'generate.suggestion.npc.mage.text' },
  ],
  enemy: [
    {
      label: 'generate.suggestion.enemy.captain.label',
      text: 'generate.suggestion.enemy.captain.text',
    },
    { label: 'generate.suggestion.enemy.cult.label', text: 'generate.suggestion.enemy.cult.text' },
    {
      label: 'generate.suggestion.enemy.beast.label',
      text: 'generate.suggestion.enemy.beast.text',
    },
  ],
};

export interface ConceptSuggestion {
  readonly label: string;
  readonly text: string;
}

export function conceptSuggestions(kind: SheetKind): readonly ConceptSuggestion[] {
  return (SUGGESTION_KEYS[kind] ?? []).map((keys) => ({
    label: message(keys.label),
    text: message(keys.text),
  }));
}

function isSuggestionText(text: string): boolean {
  return SHEET_KINDS.some((kind) => conceptSuggestions(kind).some((item) => item.text === text));
}

interface ConceptFieldsProps {
  readonly kind: SheetKind;
  readonly concept: string;
  readonly onConcept: (text: string) => void;
}

export function ConceptFields({ kind, concept, onConcept }: ConceptFieldsProps) {
  const [pending, setPending] = useState<string | undefined>(undefined);
  const rootRef = useRef<HTMLDivElement>(null);
  const suggestions = conceptSuggestions(kind);
  const state = conceptState(concept);
  const length = conceptLength(concept);

  function focusIn(selector: string) {
    rootRef.current?.querySelector<HTMLElement>(selector)?.focus();
  }

  function choose(text: string) {
    if (trimConcept(concept) === '' || isSuggestionText(concept)) {
      onConcept(text);
      focusIn('textarea');
      return;
    }
    setPending(text);
    requestAnimationFrame(() => focusIn('.lg-generate__confirm button'));
  }

  function replace() {
    if (pending !== undefined) {
      onConcept(pending);
    }
    setPending(undefined);
    focusIn('textarea');
  }

  function keepMine() {
    setPending(undefined);
    focusIn('textarea');
  }

  return (
    <div className="lg-generate__field" ref={rootRef}>
      <Field
        label={generationCopy('generate.conceptLabel', kind)}
        id="generate-concept"
        multiline
        rows={6}
        value={concept}
        onChange={onConcept}
        error={state === 'tooLong' ? message('generate.tooLong') : undefined}
        describedBy="generate-concept-language generate-concept-count"
      />
      {suggestions.length > 0 && (
        <div className="lg-generate__suggestions">
          <span className="lg-generate__try">{message('generate.suggestions.try')}</span>
          <div
            role="group"
            aria-label={message('generate.suggestions.group')}
            className="lg-generate__suggestion-list"
          >
            {suggestions.map((item) => (
              <button
                key={item.label}
                type="button"
                className="lg-generate__suggestion"
                onClick={() => choose(item.text)}
              >
                {item.label}
              </button>
            ))}
          </div>
        </div>
      )}
      {pending !== undefined && (
        <Notice
          tone="warning"
          live="polite"
          action={
            <div className="lg-generate__confirm">
              <Button variant="primary" label={message('generate.replace')} onClick={replace} />
              <Button variant="ghost" label={message('generate.keepMine')} onClick={keepMine} />
            </div>
          }
        >
          {message('generate.replaceTitle')}
        </Notice>
      )}
      <div className="lg-generate__meta">
        <div className="lg-generate__helpers">
          <p id="generate-concept-language" className="lg-generate__helper">
            {message('generate.languageNote')}
          </p>
        </div>
        <p
          id="generate-concept-count"
          className={`lg-generate__counter${state === 'tooLong' ? ' lg-generate__counter--danger' : ''}`}
          data-testid="generate-concept-count"
        >
          <span aria-hidden="true">{messageWith('generate.counter', { count: length })}</span>
          <span className="lg-generate__sr-only">
            {messageWith('generate.counterLabel', { count: length })}
          </span>
        </p>
      </div>
    </div>
  );
}
