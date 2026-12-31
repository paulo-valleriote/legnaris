import { useState } from 'react';
import type { FormEvent } from 'react';
import { failureCopy } from '../api/error_mapper';
import type { Campaign } from '../api/models/campaign';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { Select } from '../ui/select';
import { EmptyState, ErrorState } from '../ui/state';
import { useNpcLinks, useOwnedSheets } from './campaign_queries';
import { unlinkedNpcSheetIds } from './campaign_view';
import { ListLoading } from './section_heading';

export function LinkNpcForm({
  campaign,
  disabled,
  pending,
  error,
  onSubmit,
}: {
  campaign: Campaign;
  disabled: boolean;
  pending: boolean;
  error: string | undefined;
  onSubmit: (sheetId: string) => void;
}) {
  const npcs = useOwnedSheets('npc', true);
  const enemies = useOwnedSheets('enemy', true);
  const links = useNpcLinks(campaign.id, true);
  const [choice, setChoice] = useState('');
  const owned = [...(npcs.data ?? []), ...(enemies.data ?? [])];
  const linkedSheetIds = (links.data ?? []).map((link) => link.sheetId);
  const eligible = unlinkedNpcSheetIds(owned, campaign, linkedSheetIds);
  const selected = eligible.includes(choice) ? choice : (eligible[0] ?? '');
  const names = new Map(owned.map((sheet) => [sheet.id, sheet.name]));
  const loadError = npcs.error ?? enemies.error ?? links.error;
  const loaded = npcs.data !== undefined && enemies.data !== undefined && links.data !== undefined;

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (selected !== '') {
      onSubmit(selected);
    }
  };

  return (
    <form className="lg-campaign__form lg-campaign__form--inline" onSubmit={submit} noValidate>
      {loadError ? <ErrorState message={failureCopy(loadError)} /> : null}
      {loaded && eligible.length === 0 ? (
        <EmptyState message={message('campaign.noEligibleNpcs')} />
      ) : null}
      {eligible.length === 0 ? null : (
        <Select
          label={message('campaign.npcLinkLabel')}
          id="campaign-npc-sheet"
          value={selected}
          disabled={disabled || pending}
          options={eligible.map((id) => ({ value: id, label: names.get(id) ?? id }))}
          onChange={setChoice}
        />
      )}
      {error ? <ErrorState message={error} /> : null}
      <div className="lg-campaign__actions">
        {eligible.length === 0 ? null : (
          <Button
            type="submit"
            variant="outline"
            fullWidth
            label={message('campaign.npcLink')}
            loading={pending}
            disabled={disabled || selected === ''}
          />
        )}
      </div>
    </form>
  );
}

export function PlayerNpcList({ campaignId }: { campaignId: string }) {
  const links = useNpcLinks(campaignId, true);

  if (links.isError) {
    return <ErrorState message={failureCopy(links.error)} />;
  }
  if (links.data === undefined) {
    return <ListLoading />;
  }
  if (links.data.length === 0) {
    return <EmptyState message={message('campaign.playerNpcsEmpty')} />;
  }

  return (
    <ul className="lg-campaign__list" aria-label={message('campaign.npcsHeading')}>
      {links.data.map((link) => (
        <li className="lg-campaign__entry" key={link.id}>
          <span className="lg-campaign__name lg-campaign__name--revealed">{link.name}</span>
        </li>
      ))}
    </ul>
  );
}
