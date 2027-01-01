import { useState } from 'react';
import type { Ref } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { failureCopy } from '../api/error_mapper';
import type { Campaign } from '../api/models/campaign';
import { useApiClient } from '../app/providers';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Field } from '../ui/field';
import { Notice } from '../ui/notice';
import { EmptyState, ErrorState } from '../ui/state';
import { CAMPAIGNS_QUERY_KEY, seedCampaign } from './campaign_queries';

export const INVITE_PANEL_ID = 'campaign-invite-panel';

export function inviteLink(origin: string, code: string): string {
  return `${origin}/join/${encodeURIComponent(code)}`;
}

type CopyResult = 'copied' | 'failed';

function campaignInviteLink(campaign: Campaign): string | undefined {
  return campaign.inviteCode === undefined
    ? undefined
    : inviteLink(window.location.origin, campaign.inviteCode);
}

function useCopyInvite(link: string | undefined) {
  const [copied, setCopied] = useState<{ link: string; result: CopyResult } | undefined>(undefined);

  const copy = async () => {
    if (link === undefined) {
      return;
    }
    try {
      await navigator.clipboard.writeText(link);
      setCopied({ link, result: 'copied' });
    } catch {
      setCopied({ link, result: 'failed' });
    }
  };

  return { result: copied?.link === link ? copied?.result : undefined, copy };
}

function InviteLinkRow({
  id,
  link,
  variant,
}: {
  id: string;
  link: string;
  variant: 'primary' | 'outline';
}) {
  const { result, copy } = useCopyInvite(link);

  return (
    <div className="lg-campaign__invite">
      <div className="lg-campaign__invite-row">
        <div className="lg-campaign__invite-field">
          <Field label={message('invite.linkLabel')} id={id} value={link} readOnly />
        </div>
        <Button variant={variant} label={message('invite.copyLink')} onClick={() => void copy()} />
      </div>
      {result === 'copied' ? (
        <Notice tone="success" live="polite">
          {message('invite.copied')}
        </Notice>
      ) : null}
      {result === 'failed' ? <ErrorState message={message('invite.copyFailed')} /> : null}
    </div>
  );
}

function InviteCode({ code }: { code: string }) {
  return (
    <p className="lg-campaign__code">
      <span className="lg-campaign__code-label">{message('invite.codeLabel')}</span>
      <span className="lg-campaign__code-value">{code}</span>
    </p>
  );
}

export function RotateInvite({ campaign }: { campaign: Campaign }) {
  const client = useApiClient();
  const queryClient = useQueryClient();
  const [rotateOpen, setRotateOpen] = useState(false);
  const [error, setError] = useState<string | undefined>(undefined);

  const rotate = useMutation({
    mutationFn: () => client.rotateInvite(campaign.id),
    onSuccess: (next) => {
      setRotateOpen(false);
      setError(undefined);
      seedCampaign(queryClient, next);
      void queryClient.invalidateQueries({ queryKey: CAMPAIGNS_QUERY_KEY });
    },
    onError: (failure) => {
      setRotateOpen(false);
      setError(failureCopy(failure));
    },
  });

  return (
    <>
      <div className="lg-campaign__actions">
        <Button
          variant="outline"
          label={message('invite.rotate')}
          disabled={rotate.isPending}
          onClick={() => setRotateOpen(true)}
        />
      </div>

      {error ? <ErrorState message={error} /> : null}

      <Dialog
        open={rotateOpen}
        title={message('invite.rotateTitle')}
        description={message('invite.rotateMessage')}
        closeLabel={message('common.close')}
        onClose={() => {
          if (!rotate.isPending) setRotateOpen(false);
        }}
        actions={
          <>
            <Button
              variant="outline"
              label={message('invite.keepCode')}
              disabled={rotate.isPending}
              onClick={() => setRotateOpen(false)}
            />
            <Button
              variant="danger"
              label={message('invite.rotateConfirm')}
              loading={rotate.isPending}
              onClick={() => rotate.mutate()}
            />
          </>
        }
      />
    </>
  );
}

export function CurrentInviteCode({ campaign }: { campaign: Campaign }) {
  return campaign.inviteCode === undefined ? (
    <EmptyState message={message('invite.none')} />
  ) : (
    <InviteCode code={campaign.inviteCode} />
  );
}

export function InviteCard({
  campaign,
  headingRef,
}: {
  campaign: Campaign;
  headingRef: Ref<HTMLHeadingElement>;
}) {
  const link = campaignInviteLink(campaign);

  return (
    <section
      className="lg-campaign__first lg-campaign__first--accent"
      data-first-step="invite"
      aria-labelledby="campaign-first-invite-heading"
    >
      <h2
        ref={headingRef}
        tabIndex={-1}
        className="lg-campaign__heading"
        id="campaign-first-invite-heading"
      >
        {message('invite.heading')}
      </h2>
      <p className="lg-campaign__meta">{message('campaign.firstInviteNote')}</p>
      {link === undefined ? null : (
        <InviteLinkRow id="campaign-first-invite-link" link={link} variant="primary" />
      )}
      <CurrentInviteCode campaign={campaign} />
    </section>
  );
}

export function InvitePanel({ campaign }: { campaign: Campaign }) {
  const link = campaignInviteLink(campaign);

  return (
    <section
      className="lg-campaign__panel"
      id={INVITE_PANEL_ID}
      aria-labelledby="campaign-invite-heading"
    >
      <h2 className="lg-campaign__heading" id="campaign-invite-heading">
        {message('invite.heading')}
      </h2>
      {link === undefined ? null : (
        <InviteLinkRow id="campaign-invite-link" link={link} variant="outline" />
      )}
      <CurrentInviteCode campaign={campaign} />
      <RotateInvite campaign={campaign} />
    </section>
  );
}
