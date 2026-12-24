import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import type { CSSProperties, RefObject } from 'react';
import { createPortal } from 'react-dom';
import { useNavigate } from 'react-router-dom';
import { message } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';
import { useDisclosure } from '../ui/disclosure';
import type { Disclosure } from '../ui/disclosure';
import { ChevronDownIcon } from '../ui/icons';
import { SwitcherPanel } from '../ui/switcher_panel';
import type { SwitcherCopy } from '../ui/switcher_panel';
import type { SwitcherRow } from '../ui/switcher_rows';
import { useCampaign } from '../campaign/campaign_queries';
import type { Campaign } from '../api/models/campaign';
import { requestLeave } from './leave_guard';
import type { TrailEntity } from './trail_model';
import {
  useCampaignSheetSiblings,
  useCampaignSiblings,
  useOwnSheetSiblings,
} from './trail_siblings';
import type { SiblingSource } from './trail_siblings';

const VIEWPORT_GUTTER_PX = 16;
const ANCHOR_GAP_PX = 4;

export interface SwitcherSpec {
  readonly triggerLabel: MessageKey;
  readonly copy: SwitcherCopy;
}

export const SHEET_SWITCHER: SwitcherSpec = {
  triggerLabel: 'trail.switchSheet',
  copy: {
    searchLabel: message('trail.searchSheets'),
    listLabel: message('trail.listSheets'),
    loading: message('common.loading'),
    failed: message('trail.failedSheets'),
    partial: message('trail.partialSheets'),
    noMatch: message('trail.noMatch'),
    retry: message('common.retry'),
  },
};

export const CAMPAIGN_SHEET_SWITCHER: SwitcherSpec = {
  triggerLabel: 'trail.switchSheet',
  copy: {
    searchLabel: message('trail.searchSheets'),
    listLabel: message('trail.listCampaignSheets'),
    loading: message('common.loading'),
    failed: message('trail.failedCampaignSheets'),
    partial: message('trail.partialCampaignSheets'),
    noMatch: message('trail.noMatch'),
    retry: message('common.retry'),
  },
};

export const CAMPAIGN_SWITCHER: SwitcherSpec = {
  triggerLabel: 'trail.switchCampaign',
  copy: {
    searchLabel: message('trail.searchCampaigns'),
    listLabel: message('trail.listCampaigns'),
    loading: message('common.loading'),
    failed: message('trail.failedCampaigns'),
    partial: message('trail.partialCampaigns'),
    noMatch: message('trail.noMatch'),
    retry: message('common.retry'),
  },
};

export function LevelSwitcher({
  entity,
  campaignId,
}: {
  readonly entity: TrailEntity;
  readonly campaignId?: string | undefined;
}) {
  if (entity.kind === 'campaign') {
    return <CampaignLevelSwitcher currentId={entity.id} />;
  }
  if (campaignId !== undefined) {
    return <CampaignSheetLevelSwitcher campaignId={campaignId} currentId={entity.id} />;
  }
  return <SheetLevelSwitcher currentId={entity.id} />;
}

function CampaignSheetLevelSwitcher({
  campaignId,
  currentId,
}: {
  readonly campaignId: string;
  readonly currentId: string;
}) {
  const campaign = useCampaign(campaignId).data;
  if (campaign === undefined || campaign.viewerRole !== 'gm') {
    return null;
  }
  return <CampaignSheetSwitcher campaign={campaign} currentId={currentId} />;
}

function CampaignSheetSwitcher({
  campaign,
  currentId,
}: {
  readonly campaign: Campaign;
  readonly currentId: string;
}) {
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const disclosure = useDisclosure(trigger, panel, { focusFirst: false });
  const source = useCampaignSheetSiblings(disclosure.open, campaign, currentId);
  return (
    <SwitcherFrame
      spec={CAMPAIGN_SHEET_SWITCHER}
      trigger={trigger}
      panel={panel}
      disclosure={disclosure}
      source={source}
    />
  );
}

function SheetLevelSwitcher({ currentId }: { readonly currentId: string }) {
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const disclosure = useDisclosure(trigger, panel, { focusFirst: false });
  const source = useOwnSheetSiblings(disclosure.open, currentId);
  return (
    <SwitcherFrame
      spec={SHEET_SWITCHER}
      trigger={trigger}
      panel={panel}
      disclosure={disclosure}
      source={source}
    />
  );
}

function CampaignLevelSwitcher({ currentId }: { readonly currentId: string }) {
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const disclosure = useDisclosure(trigger, panel, { focusFirst: false });
  const source = useCampaignSiblings(disclosure.open, currentId);
  return (
    <SwitcherFrame
      spec={CAMPAIGN_SWITCHER}
      trigger={trigger}
      panel={panel}
      disclosure={disclosure}
      source={source}
    />
  );
}

interface SwitcherFrameProps {
  readonly spec: SwitcherSpec;
  readonly trigger: RefObject<HTMLButtonElement | null>;
  readonly panel: RefObject<HTMLDivElement | null>;
  readonly disclosure: Disclosure;
  readonly source: SiblingSource;
}

function SwitcherFrame({ spec, trigger, panel, disclosure, source }: SwitcherFrameProps) {
  const listboxId = useId();
  const navigate = useNavigate();
  const [placement, setPlacement] = useState<CSSProperties | undefined>(undefined);
  const { open, close, toggle } = disclosure;

  useLayoutEffect(() => {
    if (!open) {
      return undefined;
    }
    const place = () => {
      const anchor = trigger.current;
      const box = panel.current;
      if (anchor === null || box === null) {
        return;
      }
      const rect = anchor.getBoundingClientRect();
      const maxLeft = window.innerWidth - box.offsetWidth - VIEWPORT_GUTTER_PX;
      setPlacement({
        left: Math.max(VIEWPORT_GUTTER_PX, Math.min(rect.left, maxLeft)),
        top: rect.bottom + ANCHOR_GAP_PX,
      });
    };
    place();
    window.addEventListener('resize', place);
    return () => window.removeEventListener('resize', place);
  }, [open, trigger, panel]);

  const hidden = source.known && source.otherCount === 0 && !open;
  const host = useRef<HTMLSpanElement>(null);
  const wasHidden = useRef(hidden);

  useEffect(() => {
    const becameHidden = hidden && !wasHidden.current;
    wasHidden.current = hidden;
    if (becameHidden && document.activeElement === document.body) {
      host.current?.closest('li')?.querySelector<HTMLElement>('a[href], h1')?.focus();
    }
  }, [hidden]);

  const choose = (row: SwitcherRow) => {
    close(true);
    if (row.current) {
      return;
    }
    requestLeave(() => {
      navigate(row.href);
      window.scrollTo(0, 0);
    });
  };

  return (
    <span ref={host} className="lg-trail__switch-host">
      {hidden ? null : (
        <button
          ref={trigger}
          type="button"
          className="lg-trail__switch"
          aria-label={message(spec.triggerLabel)}
          aria-haspopup="listbox"
          aria-expanded={open}
          aria-controls={open ? listboxId : undefined}
          onClick={toggle}
        >
          <ChevronDownIcon />
        </button>
      )}
      {open
        ? createPortal(
            <SwitcherPanel
              listboxId={listboxId}
              rootRef={panel}
              style={placement}
              groups={source.groups}
              status={source.status}
              partial={source.partial}
              copy={spec.copy}
              onRetry={source.retry}
              onChoose={choose}
            />,
            document.body,
          )
        : null}
    </span>
  );
}
