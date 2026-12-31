import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import type { Dispatch, SetStateAction } from 'react';
import type { ReactNode } from 'react';
import { useLocation } from 'react-router-dom';
import { PageTrailContext } from '../ui/page_header';
import { message } from '../l10n/strings';
import type { LiveName, TrailLabels, TrailNames, TrailShape } from './trail_model';
import { trailFor } from './trail_model';

export type TrailNameKind = keyof TrailNames;

type Publish = (kind: TrailNameKind, name: LiveName | undefined) => void;

interface NameSlotState {
  readonly node: HTMLElement | null;
  readonly setNode: (node: HTMLElement | null) => void;
  readonly claimed: boolean;
  readonly setClaimed: Dispatch<SetStateAction<boolean>>;
}

interface TrailNamesState {
  readonly names: TrailNames;
  readonly shape: TrailShape;
  readonly publish: Publish;
  readonly nameSlot: NameSlotState;
}

const TrailNamesContext = createContext<TrailNamesState | undefined>(undefined);

export function trailLabels(): TrailLabels {
  return {
    sheets: message('nav.sheets'),
    campaigns: message('nav.campaigns'),
    sheet: message('nav.sheetLevel'),
    campaign: message('nav.campaignLevel'),
    npc: message('campaign.npcLinkLabel'),
    generate: message('nav.generateLevel'),
    account: message('account.title'),
    feedback: message('feedback.level'),
    plans: message('plans.title'),
    join: message('join.title'),
    notFound: message('notFound.title'),
  };
}

export function TrailNamesProvider({ children }: { readonly children: ReactNode }) {
  const { pathname } = useLocation();
  const [names, setNames] = useState<TrailNames>({});
  const [slotNode, setSlotNode] = useState<HTMLElement | null>(null);
  const [claimed, setClaimed] = useState(false);
  const nameSlot = useMemo<NameSlotState>(
    () => ({ node: slotNode, setNode: setSlotNode, claimed, setClaimed }),
    [slotNode, claimed],
  );
  const publish = useCallback<Publish>(
    (kind, live) =>
      setNames((current) => {
        const previous = current[kind];
        if (previous?.id === live?.id && previous?.name === live?.name) {
          return current;
        }
        return { ...current, [kind]: live };
      }),
    [],
  );
  const value = useMemo<TrailNamesState>(
    () => ({
      names,
      nameSlot,
      shape: trailFor(pathname, names, trailLabels()),
      publish,
    }),
    [names, pathname, nameSlot, publish],
  );
  return (
    <TrailNamesContext.Provider value={value}>
      <PageTrailContext.Provider value={true}>{children}</PageTrailContext.Provider>
    </TrailNamesContext.Provider>
  );
}

export function useTrailName(
  kind: TrailNameKind,
  id: string | undefined,
  name: string | undefined,
): void {
  const context = useContext(TrailNamesContext);
  const publish = context?.publish;
  useEffect(() => {
    if (publish === undefined || id === undefined || name === undefined) {
      return;
    }
    publish(kind, { id, name });
  }, [publish, kind, id, name]);
}

export function useInTrail(): boolean {
  return useContext(TrailNamesContext) !== undefined;
}

export function useTrailShape(): TrailShape {
  return useContext(TrailNamesContext)?.shape ?? { kind: 'roots' };
}

export function useSheetNameInTrail(): boolean {
  const shape = useContext(TrailNamesContext)?.shape;
  if (shape === undefined || shape.kind !== 'path') {
    return false;
  }
  return shape.levels[shape.levels.length - 1]?.entity?.kind === 'sheet';
}

export function useTrailNameSlot(): NameSlotState | undefined {
  return useContext(TrailNamesContext)?.nameSlot;
}

export function TrailTitleText({
  label,
  hostsSheetName,
}: {
  readonly label: string;
  readonly hostsSheetName: boolean;
}) {
  const nameClaimed = useContext(TrailNamesContext)?.nameSlot.claimed ?? false;
  const attach = useContext(TrailNamesContext)?.nameSlot.setNode;
  if (!hostsSheetName || attach === undefined) {
    return <>{label}</>;
  }
  return (
    <>
      <span className="lg-trail__name-slot" ref={attach} />
      {nameClaimed ? null : label}
    </>
  );
}
