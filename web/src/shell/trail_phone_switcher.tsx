import { useLayoutEffect, useId, useRef, useState } from 'react';
import type { CSSProperties, RefObject } from 'react';
import { createPortal } from 'react-dom';
import { useNavigate } from 'react-router-dom';
import { useCampaign } from '../campaign/campaign_queries';
import type { Campaign } from '../api/models/campaign';
import { message } from '../l10n/strings';
import { useDisclosure } from '../ui/disclosure';
import { ChevronDownIcon } from '../ui/icons';
import { SwitcherPanel } from '../ui/switcher_panel';
import type { SwitcherPanelProps } from '../ui/switcher_panel';
import type { SwitcherGroup, SwitcherRow } from '../ui/switcher_rows';
import { requestLeave } from './leave_guard';
import type { TrailEntity } from './trail_model';
import {
  useCampaignSheetSiblings,
  useCampaignSiblings,
  useOwnSheetSiblings,
} from './trail_siblings';
import type { SiblingSource } from './trail_siblings';
import { CAMPAIGN_SHEET_SWITCHER, CAMPAIGN_SWITCHER, SHEET_SWITCHER } from './trail_switcher';
import type { SwitcherSpec } from './trail_switcher';

interface PhoneSwitcherProps {
  readonly entity: TrailEntity;
  readonly campaignId?: string | undefined;
  readonly destinations: readonly SwitcherRow[];
}

interface PanelBox {
  readonly top: number;
  readonly maxHeight: number;
}

function visibleBottom(): number {
  const viewport = window.visualViewport;
  return viewport ? viewport.offsetTop + viewport.height : window.innerHeight;
}

function usePanelBox(open: boolean, host: RefObject<HTMLElement | null>): PanelBox | undefined {
  const [box, setBox] = useState<PanelBox | undefined>(undefined);
  useLayoutEffect(() => {
    if (!open) {
      return undefined;
    }
    const place = () => {
      const top = Math.max(0, host.current?.closest('nav')?.getBoundingClientRect().bottom ?? 0);
      setBox({ top, maxHeight: Math.max(0, visibleBottom() - top) });
    };
    place();
    window.addEventListener('resize', place);
    window.visualViewport?.addEventListener('resize', place);
    window.visualViewport?.addEventListener('scroll', place);
    return () => {
      window.removeEventListener('resize', place);
      window.visualViewport?.removeEventListener('resize', place);
      window.visualViewport?.removeEventListener('scroll', place);
    };
  }, [open, host]);
  return box;
}

export function PhoneSwitcher({ entity, campaignId, destinations }: PhoneSwitcherProps) {
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const disclosure = useDisclosure(trigger, panel, { focusFirst: false });
  const listboxId = useId();
  const host = useRef<HTMLSpanElement>(null);
  const box = usePanelBox(disclosure.open, host);
  const { open, toggle, close } = disclosure;
  const navigate = useNavigate();

  const bodyProps = {
    listboxId,
    destinations,
    box,
    rootRef: panel,
    onChoose: (row: SwitcherRow) => {
      close(true);
      if (row.current) {
        return;
      }
      requestLeave(() => {
        navigate(row.href);
        window.scrollTo(0, 0);
      });
    },
  };

  return (
    <span ref={host} className="lg-trail__switch-host">
      <button
        ref={trigger}
        type="button"
        className="lg-trail__switch lg-trail__switch--phone"
        aria-label={message(
          entity.kind === 'campaign' ? 'trail.switchCampaign' : 'trail.switchSheet',
        )}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={open ? listboxId : undefined}
        onClick={toggle}
      >
        <ChevronDownIcon />
      </button>
      {open && box !== undefined
        ? createPortal(
            <PhoneSwitcherBody entity={entity} campaignId={campaignId} {...bodyProps} />,
            document.body,
          )
        : null}
    </span>
  );
}

interface BodyProps {
  readonly entity: TrailEntity;
  readonly campaignId?: string | undefined;
  readonly listboxId: string;
  readonly destinations: readonly SwitcherRow[];
  readonly box: PanelBox | undefined;
  readonly rootRef: RefObject<HTMLDivElement | null>;
  readonly onChoose: (row: SwitcherRow) => void;
}

function PhoneSwitcherBody(props: BodyProps) {
  if (props.entity.kind === 'campaign') {
    return <CampaignPhoneList id={props.entity.id} {...props} />;
  }
  if (props.campaignId !== undefined) {
    return <CampaignSheetPhoneList campaignId={props.campaignId} id={props.entity.id} {...props} />;
  }
  return <OwnSheetPhoneList id={props.entity.id} {...props} />;
}

function CampaignPhoneList({ id, ...props }: BodyProps & { readonly id: string }) {
  const source = useCampaignSiblings(true, id);
  return <PhoneList source={source} spec={CAMPAIGN_SWITCHER} {...props} />;
}

function OwnSheetPhoneList({ id, ...props }: BodyProps & { readonly id: string }) {
  const source = useOwnSheetSiblings(true, id);
  return <PhoneList source={source} spec={SHEET_SWITCHER} {...props} />;
}

function CampaignSheetPhoneList({
  campaignId,
  id,
  ...props
}: BodyProps & { readonly campaignId: string; readonly id: string }) {
  const campaign = useCampaign(campaignId).data;
  if (campaign === undefined || campaign.viewerRole !== 'gm') {
    return <DestinationsOnly {...props} />;
  }
  return <GmCampaignSheetList campaign={campaign} id={id} {...props} />;
}

function GmCampaignSheetList({
  campaign,
  id,
  ...props
}: BodyProps & { readonly campaign: Campaign; readonly id: string }) {
  const source = useCampaignSheetSiblings(true, campaign, id);
  return <PhoneList source={source} spec={CAMPAIGN_SHEET_SWITCHER} {...props} />;
}

function DestinationsOnly(props: BodyProps) {
  return (
    <PhonePanel
      {...props}
      groups={[]}
      status="ready"
      partial={false}
      copy={SHEET_SWITCHER.copy}
      onRetry={() => undefined}
      searchable={false}
    />
  );
}

function PhoneList({
  source,
  spec,
  ...props
}: BodyProps & { readonly source: SiblingSource; readonly spec: SwitcherSpec }) {
  return (
    <PhonePanel
      {...props}
      groups={source.groups}
      status={source.status}
      partial={source.partial}
      copy={spec.copy}
      onRetry={source.retry}
      searchable
    />
  );
}

function PhonePanel(
  props: BodyProps &
    Pick<SwitcherPanelProps, 'groups' | 'status' | 'partial' | 'copy' | 'onRetry' | 'searchable'>,
) {
  const pinned: SwitcherGroup = {
    id: 'destinations',
    title: message('trail.goTo'),
    rows: props.destinations,
  };
  const style: CSSProperties | undefined =
    props.box === undefined ? undefined : { top: props.box.top, maxHeight: props.box.maxHeight };
  return (
    <SwitcherPanel
      listboxId={props.listboxId}
      rootRef={props.rootRef}
      style={style}
      className="lg-switcher--phone"
      groups={props.groups}
      status={props.status}
      partial={props.partial}
      copy={props.copy}
      onRetry={props.onRetry}
      onChoose={props.onChoose}
      pinned={pinned}
      searchable={props.searchable}
      autoFocusSearch={false}
    />
  );
}
