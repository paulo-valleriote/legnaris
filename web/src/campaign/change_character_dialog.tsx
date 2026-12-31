import { useState } from 'react';
import type { FormEvent } from 'react';
import { message } from '../l10n/strings';
import { useCompactNav } from '../shell/compact_nav';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Select } from '../ui/select';
import { ErrorState } from '../ui/state';
import type { CreateTarget, EligibleTemplate } from './create_sheets_section';
import { NewCharacterButtons } from './new_character_buttons';

export interface SheetOption {
  readonly value: string;
  readonly label: string;
}

export function ChangeCharacterDialog({
  options,
  templates,
  disabled,
  pending,
  error,
  onReplace,
  onUnlink,
  onCreate,
  onClose,
}: {
  options: readonly SheetOption[];
  templates: readonly EligibleTemplate[];
  disabled: boolean;
  pending: boolean;
  error: string | undefined;
  onReplace: (sheetId: string) => void;
  onUnlink: () => void;
  onCreate: (target: CreateTarget) => void;
  onClose: () => void;
}) {
  const compact = useCompactNav();
  const [choice, setChoice] = useState('');
  const selected = options.some((option) => option.value === choice) ? choice : '';

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (selected !== '') {
      onReplace(selected);
    }
  };

  return (
    <Dialog
      open
      title={message('campaign.changeCharacter')}
      closeLabel={message('common.close')}
      placement={compact ? 'bottom' : 'center'}
      onClose={onClose}
    >
      <div className="lg-campaign__chooser">
        {options.length === 0 ? (
          <p className="lg-campaign__meta">{message('campaign.noOtherSheet')}</p>
        ) : (
          <form className="lg-campaign__chooser-group" onSubmit={submit} noValidate>
            <Select
              label={message('campaign.linkLabel')}
              id="campaign-character-sheet"
              value={selected}
              disabled={disabled || pending}
              hint={message('campaign.linkHint')}
              options={[{ value: '', label: message('campaign.chooseSheet') }, ...options]}
              onChange={setChoice}
            />
            <Button
              type="submit"
              label={message('campaign.replace')}
              loading={pending}
              disabled={disabled || selected === ''}
            />
          </form>
        )}
        {error ? <ErrorState message={error} /> : null}
        <div className="lg-campaign__chooser-group lg-campaign__chooser-more">
          <NewCharacterButtons templates={templates} onOpen={onCreate} />
          <Button
            variant="ghost"
            className="lg-campaign__unlink"
            label={message('campaign.unlink')}
            disabled={disabled || pending}
            onClick={onUnlink}
          />
        </div>
      </div>
    </Dialog>
  );
}
