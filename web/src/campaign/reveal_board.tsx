import { useEffect, useRef } from 'react';
import type { RefObject } from 'react';
import { Link } from 'react-router-dom';
import { failureCopy } from '../api/error_mapper';
import type { NpcLink } from '../api/models/campaign';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { SheetMoreMenu } from '../ui/sheet_more_menu';
import { ErrorState } from '../ui/state';
import { useNpcLinks } from './campaign_queries';
import { ListLoading, SectionHeading } from './section_heading';

const HIDDEN_ID = 'campaign-hidden-heading';
const VISIBLE_ID = 'campaign-visible-heading';
const EMPTY_ID = 'campaign-first-npc-heading';

export function RevealBoard({
  campaignId,
  pending,
  disabled,
  failed,
  alone,
  onToggle,
  onUnlink,
  onNew,
}: {
  campaignId: string;
  pending: boolean;
  disabled: boolean;
  failed: boolean;
  alone: boolean;
  onToggle: (link: NpcLink) => void;
  onUnlink: (link: NpcLink) => void;
  onNew: () => void;
}) {
  const links = useNpcLinks(campaignId, true);
  const hiddenHeadingRef = useRef<HTMLDivElement>(null);
  const emptyHeadingRef = useRef<HTMLHeadingElement>(null);
  const movedRef = useRef<string | undefined>(undefined);
  const unlinkingRef = useRef<string | undefined>(undefined);
  const openedNewRef = useRef(false);
  const all = links.data ?? [];
  const empty = links.data !== undefined && links.data.length === 0;
  const hidden = all.filter((link) => !link.revealed);
  const visible = all.filter((link) => link.revealed);

  useEffect(() => {
    if (failed) {
      movedRef.current = undefined;
      unlinkingRef.current = undefined;
    }
  }, [failed]);

  useEffect(() => {
    const unlinking = unlinkingRef.current;
    if (unlinking !== undefined && !links.data?.some((link) => link.sheetId === unlinking)) {
      unlinkingRef.current = undefined;
      if (document.activeElement === document.body) {
        (hiddenHeadingRef.current ?? emptyHeadingRef.current)?.focus();
      }
    }
  }, [links.data]);

  useEffect(() => {
    if (!empty && openedNewRef.current) {
      openedNewRef.current = false;
      if (document.activeElement === document.body) {
        hiddenHeadingRef.current?.focus();
      }
    }
  }, [empty]);

  const tile = (link: NpcLink) => (
    <Tile
      key={link.id}
      campaignId={campaignId}
      link={link}
      pending={pending}
      movedRef={movedRef}
      onToggle={() => {
        movedRef.current = link.sheetId;
        onToggle(link);
      }}
      onUnlink={() => {
        unlinkingRef.current = link.sheetId;
        onUnlink(link);
      }}
    />
  );

  if (empty) {
    return (
      <section
        className={`lg-campaign__first lg-campaign__first--npc${
          alone ? '' : ' lg-campaign__first--accent lg-campaign__first--row'
        }`}
        data-first-step="npc"
        aria-labelledby={EMPTY_ID}
      >
        <div className="lg-campaign__first-text">
          <h2 ref={emptyHeadingRef} tabIndex={-1} className="lg-campaign__heading" id={EMPTY_ID}>
            {message('campaign.firstNpcHeading')}
          </h2>
          <p className="lg-campaign__meta">{message('campaign.firstNpcNote')}</p>
        </div>
        <Button
          variant={alone ? 'outline' : 'primary'}
          label={message('campaign.newNpc')}
          disabled={disabled}
          onClick={() => {
            openedNewRef.current = true;
            onNew();
          }}
        />
      </section>
    );
  }

  return (
    <div className="lg-campaign__stage">
      <section className="lg-campaign__side" aria-labelledby={HIDDEN_ID}>
        <div ref={hiddenHeadingRef} tabIndex={-1}>
          <SectionHeading
            id={HIDDEN_ID}
            label={message('campaign.hiddenHeading')}
            count={hidden.length}
          />
        </div>
        {links.isError ? <ErrorState message={failureCopy(links.error)} /> : null}
        {links.isPending ? <ListLoading /> : null}
        {hidden.length === 0 ? null : (
          <ul className="lg-campaign__tiles" aria-labelledby={HIDDEN_ID}>
            {hidden.map(tile)}
          </ul>
        )}
        {links.isPending ? null : (
          <Button
            variant="outline"
            className="lg-campaign__new"
            disabled={disabled}
            onClick={onNew}
          >
            <span>{message('campaign.newNpc')}</span>{' '}
            <span className="lg-campaign__meta">{message('campaign.newNpcHint')}</span>
          </Button>
        )}
      </section>
      <section
        className="lg-campaign__side lg-campaign__side--visible"
        aria-labelledby={VISIBLE_ID}
      >
        <SectionHeading
          id={VISIBLE_ID}
          label={message('campaign.visibleHeading')}
          count={visible.length}
        />
        {visible.length === 0 ? null : (
          <ul className="lg-campaign__tiles" aria-labelledby={VISIBLE_ID}>
            {visible.map(tile)}
          </ul>
        )}
      </section>
    </div>
  );
}

function Tile({
  campaignId,
  link,
  pending,
  movedRef,
  onToggle,
  onUnlink,
}: {
  campaignId: string;
  link: NpcLink;
  pending: boolean;
  movedRef: RefObject<string | undefined>;
  onToggle: () => void;
  onUnlink: () => void;
}) {
  const toggleRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (movedRef.current === link.sheetId) {
      movedRef.current = undefined;
      if (document.activeElement === document.body) {
        toggleRef.current?.focus();
      }
    }
  }, [movedRef, link.sheetId]);

  return (
    <li className="lg-campaign__tile">
      <div className="lg-campaign__member">
        <Link
          className="lg-campaign__name lg-campaign__pc-link"
          to={`/campaigns/${campaignId}/npcs/${link.sheetId}`}
          aria-label={messageWith('campaign.openNpc', { name: link.name })}
        >
          {link.name}
        </Link>
        <span className="lg-campaign__meta">
          {message(link.kind === 'enemy' ? 'kind.enemy' : 'kind.npc')}
        </span>
      </div>
      <Button
        ref={toggleRef}
        variant={link.revealed ? 'outline' : 'primary'}
        label={message(link.revealed ? 'campaign.hideShort' : 'campaign.revealShort')}
        name={messageWith(
          link.revealed ? 'campaign.hideNpcAccessible' : 'campaign.revealNpcAccessible',
          { name: link.name },
        )}
        ariaPressed={link.revealed}
        disabled={pending}
        onClick={onToggle}
      />
      {link.isOwner ? (
        <SheetMoreMenu
          label={messageWith('sheets.moreFor', { name: link.name })}
          busy={false}
          actions={[
            {
              id: 'unlink',
              label: message('campaign.unlinkAction'),
              danger: true,
              disabled: pending,
              onSelect: onUnlink,
            },
          ]}
        />
      ) : null}
    </li>
  );
}
