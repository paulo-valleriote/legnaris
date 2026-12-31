import { useState } from 'react';
import type { FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { failureCopy } from '../api/error_mapper';
import type { Campaign } from '../api/models/campaign';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { ChevronRightIcon } from '../ui/icons';
import { Select } from '../ui/select';
import { EmptyState, ErrorState } from '../ui/state';
import { useOwnedCharacterSheets } from './campaign_queries';
import { linkableSheetIds, linkedCharacterSheet } from './campaign_view';
import { updatedText } from './campaigns_screen';
import { SectionHeading } from './section_heading';

export function LinkCharacterForm({
  campaign,
  onUnlink,
  disabled,
  pending,
  error,
  onSubmit,
}: {
  campaign: Campaign;
  onUnlink: () => void;
  disabled: boolean;
  pending: boolean;
  error: string | undefined;
  onSubmit: (sheetId: string) => void;
}) {
  const owned = useOwnedCharacterSheets(true);
  const [choice, setChoice] = useState('');
  const sheets = owned.data ?? [];
  const linked = linkedCharacterSheet(sheets, campaign.id);
  const eligible = owned.data === undefined ? [] : linkableSheetIds(owned.data, campaign);
  const selected = eligible.includes(choice) ? choice : '';
  const names = new Map(sheets.map((sheet) => [sheet.id, sheet.name]));
  const showLink = eligible.length > 0 || linked === undefined;
  const updated = linked === undefined ? undefined : updatedText(linked.updatedAt);

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (selected !== '') {
      onSubmit(selected);
    }
  };

  return (
    <section className="lg-campaign__section" aria-labelledby={`campaign-link-${campaign.id}`}>
      <SectionHeading id={`campaign-link-${campaign.id}`} label={message('campaign.linkHeading')} />
      {owned.isError ? <ErrorState message={failureCopy(owned.error)} /> : null}
      {linked === undefined ? null : (
        <ul className="lg-campaign__cards" aria-label={message('campaign.linkedCharacter')}>
          <li className="lg-campaign__card">
            <Link
              className="lg-campaign__card-title"
              to={`/sheets/${encodeURIComponent(linked.id)}`}
              aria-label={messageWith('campaign.openCharacter', { name: linked.name })}
            >
              <span className="lg-campaign__card-name">{linked.name}</span>
              <span className="lg-campaign__card-arrow">
                <ChevronRightIcon />
              </span>
            </Link>
            {updated === undefined ? null : (
              <span className="lg-campaign__card-foot">{updated}</span>
            )}
          </li>
        </ul>
      )}
      {owned.data !== undefined && linked === undefined && eligible.length === 0 ? (
        <EmptyState message={message('campaign.noEligibleSheets')} />
      ) : null}
      <form className="lg-campaign__form" onSubmit={submit} noValidate>
        {eligible.length === 0 ? null : (
          <Select
            label={message('campaign.linkLabel')}
            id="campaign-character-sheet"
            value={selected}
            disabled={disabled || pending}
            hint={linked === undefined ? undefined : message('campaign.linkHint')}
            options={[
              { value: '', label: message('campaign.chooseSheet') },
              ...eligible.map((id) => ({ value: id, label: names.get(id) ?? id })),
            ]}
            onChange={setChoice}
          />
        )}
        {error ? <ErrorState message={error} /> : null}
        <div className="lg-campaign__actions">
          {showLink ? (
            <Button
              type="submit"
              label={message(linked === undefined ? 'campaign.link' : 'campaign.replace')}
              loading={pending}
              disabled={disabled || selected === ''}
            />
          ) : null}
          {linked === undefined ? null : (
            <Button
              variant="outline"
              label={message('campaign.unlink')}
              disabled={disabled || pending}
              onClick={onUnlink}
            />
          )}
        </div>
      </form>
    </section>
  );
}
