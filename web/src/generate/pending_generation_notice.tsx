import { useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { failureCopy, failureKind } from '../api/error_mapper';
import type { SheetKind } from '../api/models/plan';
import { useApiClient } from '../app/providers';
import { PLAN_QUERY_KEY, usePlanUsage } from '../catalog/queries';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Notice } from '../ui/notice';
import { POLL_INTERVAL_MS } from './generation_flow';
import { conceptExcerpt, pendingCopy, relativeAge } from './pending_copy';
import './generate.css';

export interface PendingHere {
  readonly templateId: string;
  readonly kind: SheetKind;
}

export interface PendingGenerationNoticeProps {
  readonly here?: PendingHere;
  readonly onOpenHere?: (generationId: string) => void;
}

const GENERATION_KEY = 'generation';

const MINUTE_MS = 60_000;

function focusPageHeading(): void {
  const heading = document.querySelector<HTMLElement>(
    '.lg-trail__title, .lg-nav__title, .lg-page-header__title',
  );
  if (heading === null) {
    return;
  }
  heading.setAttribute('tabindex', '-1');
  heading.focus();
}

export function PendingGenerationNotice({ here, onOpenHere }: PendingGenerationNoticeProps) {
  const client = useApiClient();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const plan = usePlanUsage();
  const targetId =
    plan.data === undefined
      ? null
      : (plan.data.activeGenerationId ?? plan.data.pendingGenerationId);
  const [discardOpen, setDiscardOpen] = useState(false);
  const [discarding, setDiscarding] = useState(false);
  const [discardError, setDiscardError] = useState<string | undefined>(undefined);
  const keepRef = useRef<HTMLButtonElement>(null);

  const generation = useQuery({
    queryKey: [GENERATION_KEY, targetId],
    queryFn: () => client.getGeneration(targetId ?? ''),
    enabled: targetId !== null,
    retry: false,
    refetchOnWindowFocus: false,
    refetchInterval: (query) =>
      query.state.data?.status === 'queued' || query.state.data?.status === 'running'
        ? POLL_INTERVAL_MS
        : false,
  });

  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), MINUTE_MS);
    return () => clearInterval(timer);
  }, []);

  const status = generation.data?.status;
  const settled =
    status === 'succeeded' || status === 'failed' || status === 'accepted' || generation.isError;

  useEffect(() => {
    if (settled) {
      void queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
    }
  }, [settled, targetId, queryClient]);

  const data = generation.data;
  if (
    targetId === null ||
    data === undefined ||
    data.status === 'failed' ||
    data.status === 'accepted'
  ) {
    return null;
  }

  const active = data.status === 'queued' || data.status === 'running';
  const excerpt = conceptExcerpt(data.concept);
  const readyAgo = active ? undefined : relativeAge(data.finishedAt, now);
  const meta = [
    excerpt === undefined ? undefined : messageWith('pending.excerpt', { excerpt }),
    readyAgo === undefined ? undefined : messageWith('pending.readyAgo', { time: readyAgo }),
  ]
    .filter((part): part is string => part !== undefined)
    .join(' \u00b7 ');

  const sameScreen =
    here !== undefined && here.templateId === data.templateId && here.kind === data.kind;

  const open = () => {
    if (sameScreen && onOpenHere !== undefined) {
      onOpenHere(data.id);
      return;
    }
    navigate(`/generate/${encodeURIComponent(data.templateId)}?kind=${data.kind}`, {
      state: { generationId: data.id },
    });
  };

  function closeDiscard() {
    setDiscardOpen(false);
    setDiscardError(undefined);
  }

  const discard = async () => {
    setDiscarding(true);
    setDiscardError(undefined);
    try {
      await client.discardGeneration(data.id);
    } catch (error: unknown) {
      const kind = failureKind(error);
      if (kind !== 'notFound' && kind !== 'conflict') {
        setDiscarding(false);
        setDiscardError(failureCopy(error));
        return;
      }
    }
    setDiscarding(false);
    setDiscardOpen(false);
    setDiscardError(undefined);
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY }),
      queryClient.invalidateQueries({ queryKey: [GENERATION_KEY] }),
    ]);
    focusPageHeading();
  };

  return (
    <>
      <Notice
        tone="info"
        live="polite"
        className="lg-pending"
        action={
          active ? (
            <Button variant="secondary" label={message('generate.resumeOpen')} onClick={open} />
          ) : (
            <>
              <Button
                variant="ghost"
                label={message('sheet.pending.discardShort')}
                onClick={() => setDiscardOpen(true)}
              />
              <Button variant="primary" label={message('pending.review')} onClick={open} />
            </>
          )
        }
      >
        <span className="lg-pending__title">
          {active
            ? pendingCopy('pending.progress', data.kind)
            : pendingCopy('pending.ready', data.kind)}
        </span>
        {meta === '' ? null : <span className="lg-pending__meta">{meta}</span>}
      </Notice>
      <Dialog
        open={discardOpen}
        title={pendingCopy('pending.discardTitle', data.kind)}
        description={message('pending.discardBody')}
        error={discardError}
        onClose={closeDiscard}
        initialFocusRef={keepRef}
        actions={
          <>
            <Button
              ref={keepRef}
              variant="secondary"
              label={message('pending.keep')}
              onClick={closeDiscard}
            />
            <Button
              variant="danger"
              label={message('sheet.pending.discardShort')}
              loading={discarding}
              onClick={() => void discard()}
            />
          </>
        }
      />
    </>
  );
}
