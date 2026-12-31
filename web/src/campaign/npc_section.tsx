import { useState } from 'react';
import type { FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { failureCopy } from '../api/error_mapper';
import type { Campaign, NpcKind, NpcLink } from '../api/models/campaign';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { ChevronRightIcon } from '../ui/icons';
import { Select } from '../ui/select';
import { EmptyState, ErrorState } from '../ui/state';
import { useNpcLinks, useOwnedSheets } from './campaign_queries';
import { unlinkedNpcSheetIds } from './campaign_view';
import { ListLoading } from './section_heading';

function npcKindLabel(kind: NpcKind): string {
  return kind === 'enemy' ? message('kind.enemy') : message('kind.npc');
}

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
            label={message('campaign.npcLink')}
            loading={pending}
            disabled={disabled || selected === ''}
          />
        )}
      </div>
    </form>
  );
}

export function NpcLinks({
  campaignId,
  mode,
  pending,
  onUnlink,
  onToggle,
}: {
  campaignId: string;
  mode: 'gm' | 'player';
  pending: boolean;
  onUnlink?: (link: NpcLink) => void;
  onToggle?: (link: NpcLink) => void;
}) {
  const links = useNpcLinks(campaignId, true);
  const gm = mode === 'gm';

  if (links.isError) {
    return <ErrorState message={failureCopy(links.error)} />;
  }
  if (links.data === undefined) {
    return <ListLoading />;
  }
  if (links.data.length === 0) {
    return <EmptyState message={message(gm ? 'campaign.npcsEmpty' : 'campaign.playerNpcsEmpty')} />;
  }

  return (
    <ul className="lg-campaign__cards" aria-label={message('campaign.npcsHeading')}>
      {links.data.map((link) => (
        <li className={`lg-campaign__card${gm ? '' : ' lg-campaign__card--static'}`} key={link.id}>
          {gm ? (
            <Link
              className="lg-campaign__card-title"
              to={`/campaigns/${campaignId}/npcs/${link.sheetId}`}
              aria-label={messageWith('campaign.openNpc', { name: link.name })}
            >
              <span className="lg-campaign__card-name">{link.name}</span>
              <span className="lg-campaign__card-arrow">
                <ChevronRightIcon />
              </span>
            </Link>
          ) : (
            <span className="lg-campaign__card-name">{link.name}</span>
          )}
          {gm ? (
            <span className="lg-campaign__meta">
              {npcKindLabel(link.kind)} ·{' '}
              {messageWith('campaign.npcOwner', {
                name: link.ownerName === '' ? message('campaign.unnamed') : link.ownerName,
              })}
            </span>
          ) : null}
          {gm ? (
            <span
              className={`lg-campaign__visibility${link.revealed ? ' lg-campaign__visibility--on' : ''}`}
            >
              {message(link.revealed ? 'campaign.npcVisible' : 'campaign.npcHidden')}
            </span>
          ) : null}
          {gm ? (
            <div className="lg-campaign__card-actions">
              <Button
                variant="outline"
                size="sm"
                label={
                  link.revealed
                    ? message('campaign.hideNpcAction')
                    : message('campaign.revealNpcAction')
                }
                name={messageWith(
                  link.revealed ? 'campaign.hideNpcAccessible' : 'campaign.revealNpcAccessible',
                  { name: link.name },
                )}
                ariaPressed={link.revealed}
                disabled={pending}
                onClick={() => onToggle?.(link)}
              />
              {link.isOwner ? (
                <Button
                  variant="ghost"
                  size="sm"
                  label={message('campaign.unlinkAction')}
                  name={messageWith('campaign.unlinkNpc', { name: link.name })}
                  disabled={pending}
                  onClick={() => onUnlink?.(link)}
                />
              ) : null}
            </div>
          ) : null}
        </li>
      ))}
    </ul>
  );
}
