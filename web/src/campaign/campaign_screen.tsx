import { useEffect, useRef, useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom';
import { failureCopy, failureKind } from '../api/error_mapper';
import type { Campaign, CampaignMember } from '../api/models/campaign';
import type { SheetKind } from '../api/models/plan';
import type { Sheet } from '../api/models/sheet';
import type { MemberAction } from '../api/client';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Notice } from '../ui/notice';
import { useTrailName } from '../shell/trail_names';
import { ErrorState, LoadingState } from '../ui/state';
import { PLAN_QUERY_KEY, ownedSheetsKey } from '../catalog/queries';
import { CreateSheetDialog } from '../catalog/create_sheet_dialog';
import { InvitePanel } from './invite_panel';
import { CampaignHeader } from './campaign_header';
import { CampaignSettings } from './campaign_settings';
import {
  CAMPAIGNS_QUERY_KEY,
  campaignKey,
  campaignSheetsKey,
  npcLinksKey,
  seedCampaign,
  useCampaign,
  useCampaignSheets,
  useNpcLinks,
  useOwnedCharacterSheets,
} from './campaign_queries';
import {
  canDeleteCampaign,
  canLinkCharacter,
  hasLinkedCharacter,
  isDeleting,
  isSelf,
} from './campaign_view';
import { useApiClient } from '../app/providers';
import { CampaignChat } from '../chat/chat_panel';
import { PlayerCharacter } from './player_character';
import { PartyPanel } from './party_panel';
import { CreateSheetsSection, type CreateTarget } from './create_sheets_section';
import { LinkedSheets } from './linked_sheets';
import { MemberRow, memberName } from './member_list';
import { LinkNpcForm, NpcLinks } from './npc_section';
import { SectionHeading } from './section_heading';
import './campaign.css';

type Pending =
  { kind: 'remove'; member: CampaignMember } | { kind: 'leave' } | { kind: 'delete' } | null;

type MemberCommand = { userId: string; action: MemberAction | 'remove' };

function CampaignBody({ campaign }: { campaign: Campaign }) {
  const client = useApiClient();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const location = useLocation();
  const joinedNameValue = (location.state as { joinedName?: unknown } | null)?.joinedName;
  const joinedName = typeof joinedNameValue === 'string' ? joinedNameValue : undefined;
  const arrivalRef = useRef<HTMLDivElement>(null);
  const [pending, setPending] = useState<Pending>(null);
  const [notice, setNotice] = useState<string | undefined>(undefined);
  const [actionError, setActionError] = useState<string | undefined>(undefined);
  const [linkError, setLinkError] = useState<string | undefined>(undefined);
  const [npcError, setNpcError] = useState<string | undefined>(undefined);
  const [npcNotice, setNpcNotice] = useState<string | undefined>(undefined);
  const [inviteOpen, setInviteOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [createTarget, setCreateTarget] = useState<CreateTarget | undefined>(undefined);
  const ownedCharacters = useOwnedCharacterSheets(campaign.viewerRole === 'player');
  useEffect(() => {
    if (joinedName !== undefined) {
      arrivalRef.current?.focus();
    }
  }, [joinedName]);
  const selfMember = campaign.members.find((member) => isSelf(campaign, member));
  const hasCharacter =
    (selfMember !== undefined && selfMember.characterName !== '') ||
    hasLinkedCharacter(ownedCharacters.data ?? [], campaign.id);

  const refreshCampaign = (next: Campaign) => {
    seedCampaign(queryClient, next);
    void queryClient.invalidateQueries({ queryKey: CAMPAIGNS_QUERY_KEY });
  };

  const refreshCharacterLinks = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: ownedSheetsKey('character') }),
      queryClient.invalidateQueries({ queryKey: campaignSheetsKey(campaign.id) }),
    ]);

  const createAndLink = async (sheet: Sheet, kind: SheetKind) => {
    if (kind === 'character') {
      const next = await client.linkCharacter(campaign.id, sheet.id);
      seedCampaign(queryClient, next);
      await Promise.all([
        refreshCharacterLinks(),
        queryClient.invalidateQueries({ queryKey: CAMPAIGNS_QUERY_KEY }),
      ]);
    } else {
      await client.linkNpc(campaign.id, sheet.id);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ownedSheetsKey(kind) }),
        queryClient.invalidateQueries({ queryKey: npcLinksKey(campaign.id) }),
      ]);
    }
    void navigate(`/sheets/${encodeURIComponent(sheet.id)}`);
  };

  const memberCommand = useMutation({
    mutationFn: ({ userId, action }: MemberCommand) =>
      action === 'remove'
        ? client.removeMember(campaign.id, userId)
        : client.changeMemberRole(campaign.id, userId, action),
    onSuccess: (next) => {
      setPending(null);
      setActionError(undefined);
      refreshCampaign(next);
    },
    onError: (error) => {
      setPending(null);
      setActionError(failureCopy(error));
      if (failureKind(error) === 'campaignNotFound') {
        void queryClient.invalidateQueries({ queryKey: campaignKey(campaign.id) });
      }
    },
  });

  const leave = useMutation({
    mutationFn: () => client.leaveCampaign(campaign.id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: CAMPAIGNS_QUERY_KEY });
      void navigate('/campaigns');
    },
    onError: (error) => {
      setPending(null);
      setActionError(failureCopy(error));
    },
  });

  const remove = useMutation({
    mutationFn: () => client.deleteCampaign(campaign.id),
    onSuccess: async () => {
      setPending(null);
      await queryClient.invalidateQueries({ queryKey: CAMPAIGNS_QUERY_KEY });
      await queryClient.invalidateQueries({ queryKey: PLAN_QUERY_KEY });
      void navigate('/campaigns');
    },
    onError: (error) => {
      setPending(null);
      setActionError(failureCopy(error));
    },
  });

  const link = useMutation({
    mutationFn: (sheetId: string) => client.linkCharacter(campaign.id, sheetId),
    onSuccess: async (next) => {
      setLinkError(undefined);
      setNotice(message('campaign.linked'));
      refreshCampaign(next);
      await refreshCharacterLinks();
    },
    onError: (error) => {
      setNotice(undefined);
      setLinkError(failureCopy(error));
    },
  });

  const unlink = useMutation({
    mutationFn: () => client.unlinkCharacter(campaign.id),
    onSuccess: async (next) => {
      setLinkError(undefined);
      setNotice(message('campaign.unlinked'));
      refreshCampaign(next);
      await refreshCharacterLinks();
    },
    onError: (error) => {
      setNotice(undefined);
      setLinkError(failureCopy(error));
    },
  });

  const linkNpc = useMutation({
    mutationFn: (sheetId: string) => client.linkNpc(campaign.id, sheetId),
    onSuccess: (link) => {
      setNpcError(undefined);
      setNpcNotice(message(link.revealed ? 'campaign.npcLinkedRevealed' : 'campaign.npcLinked'));
      void queryClient.invalidateQueries({ queryKey: npcLinksKey(campaign.id) });
    },
    onError: (error) => {
      setNpcNotice(undefined);
      setNpcError(failureCopy(error));
      if (failureKind(error) === 'notFound') {
        void queryClient.invalidateQueries({ queryKey: npcLinksKey(campaign.id) });
      }
    },
  });

  const unlinkNpc = useMutation({
    mutationFn: (sheetId: string) => client.unlinkNpc(campaign.id, sheetId),
    onSuccess: () => {
      setNpcError(undefined);
      setNpcNotice(message('campaign.npcUnlinked'));
      void queryClient.invalidateQueries({ queryKey: npcLinksKey(campaign.id) });
    },
    onError: (error) => {
      void queryClient.invalidateQueries({ queryKey: npcLinksKey(campaign.id) });
      if (failureKind(error) === 'notFound') {
        setNpcError(undefined);
        setNpcNotice(undefined);
        return;
      }
      setNpcNotice(undefined);
      setNpcError(failureCopy(error));
    },
  });

  const setRevealed = useMutation({
    mutationFn: ({
      sheetId,
      currentlyRevealed,
    }: {
      sheetId: string;
      currentlyRevealed: boolean;
    }) =>
      currentlyRevealed
        ? client.hideNpc(campaign.id, sheetId)
        : client.revealNpc(campaign.id, sheetId),
    onSuccess: (link) => {
      setNpcError(undefined);
      setNpcNotice(
        message(link.revealed ? 'campaign.npcRevealedNotice' : 'campaign.npcHiddenNotice'),
      );
      void queryClient.invalidateQueries({ queryKey: npcLinksKey(campaign.id) });
    },
    onError: (error) => {
      setNpcNotice(undefined);
      setNpcError(failureCopy(error));
      if (failureKind(error) === 'notFound') {
        void queryClient.invalidateQueries({ queryKey: npcLinksKey(campaign.id) });
      }
    },
  });

  const busy =
    memberCommand.isPending ||
    leave.isPending ||
    remove.isPending ||
    linkNpc.isPending ||
    unlinkNpc.isPending ||
    setRevealed.isPending;
  const deleting = isDeleting(campaign);
  const gm = campaign.viewerRole === 'gm';
  const sheetCount = useCampaignSheets(campaign.id, gm).data?.length;
  const npcCount = useNpcLinks(campaign.id, true).data?.length;

  const confirmPending = () => {
    if (pending?.kind === 'remove') {
      memberCommand.mutate({ userId: pending.member.userId, action: 'remove' });
    } else if (pending?.kind === 'leave') {
      leave.mutate();
    } else if (pending?.kind === 'delete') {
      remove.mutate();
    }
  };

  const closePending = () => {
    if (!busy) {
      setPending(null);
    }
  };

  const onMemberAction = (member: CampaignMember, action: MemberAction | 'remove') => {
    setActionError(undefined);
    if (action === 'remove') {
      setPending({ kind: 'remove', member });
    } else {
      memberCommand.mutate({ userId: member.userId, action });
    }
  };

  return (
    <>
      <CampaignHeader
        campaign={campaign}
        inviteOpen={inviteOpen}
        onToggleInvite={() => setInviteOpen((open) => !open)}
        settingsOpen={settingsOpen}
        onToggleSettings={() => setSettingsOpen((open) => !open)}
        leaveDisabled={busy || deleting}
        onLeave={() => setPending({ kind: 'leave' })}
      />

      {joinedName === undefined ? null : (
        <div ref={arrivalRef} tabIndex={-1} data-testid="campaign-joined-notice">
          <Notice tone="success" live="polite">
            {messageWith('campaign.joinedNotice', { name: joinedName })}
          </Notice>
        </div>
      )}

      {deleting ? (
        <Notice tone="warning" live="polite">
          {message('campaign.deleting')}
        </Notice>
      ) : null}
      {actionError ? <ErrorState message={actionError} /> : null}

      {campaign.viewerRole === 'gm' && inviteOpen ? <InvitePanel campaign={campaign} /> : null}

      {canDeleteCampaign(campaign) && settingsOpen ? (
        <CampaignSettings
          campaign={campaign}
          busy={busy}
          deleting={deleting}
          onDelete={() => setPending({ kind: 'delete' })}
        />
      ) : null}

      {canLinkCharacter(campaign) ? (
        <>
          <PlayerCharacter
            campaign={campaign}
            disabled={deleting}
            pending={link.isPending || unlink.isPending}
            error={linkError}
            onOpenChooser={() => setLinkError(undefined)}
            onLink={(sheetId, done) =>
              link.mutate(sheetId, done === undefined ? {} : { onSuccess: done })
            }
            onUnlink={(done) => unlink.mutate(undefined, { onSuccess: done })}
            onCreate={setCreateTarget}
          />
          {notice ? (
            <Notice tone="success" live="polite">
              {notice}
            </Notice>
          ) : null}
          <div className="lg-campaign__columns">
            <section className="lg-campaign__box" aria-labelledby="campaign-revealed-heading">
              <SectionHeading
                id="campaign-revealed-heading"
                label={message('campaign.npcsHeading')}
                count={npcCount}
              />
              <NpcLinks campaignId={campaign.id} mode="player" pending={false} />
            </section>
            <PartyPanel campaign={campaign} />
          </div>
        </>
      ) : (
        <div className="lg-campaign__layout">
          <div className="lg-campaign__main">
            {gm ? (
              <section className="lg-campaign__section" aria-labelledby="campaign-sheets-heading">
                <SectionHeading
                  id="campaign-sheets-heading"
                  label={message('campaign.sheetsHeading')}
                  count={sheetCount}
                />
                <LinkedSheets campaign={campaign} />
              </section>
            ) : null}

            {gm ? <CreateSheetsSection campaign={campaign} onOpen={setCreateTarget} /> : null}

            {gm ? (
              <section className="lg-campaign__section" aria-labelledby="campaign-npcs-heading">
                <SectionHeading
                  id="campaign-npcs-heading"
                  label={message('campaign.npcsHeading')}
                  count={npcCount}
                />
                <LinkNpcForm
                  campaign={campaign}
                  disabled={deleting}
                  pending={linkNpc.isPending || unlinkNpc.isPending}
                  error={npcError}
                  onSubmit={(sheetId) => linkNpc.mutate(sheetId)}
                />
                {npcNotice ? (
                  <Notice tone="success" live="polite">
                    {npcNotice}
                  </Notice>
                ) : null}
                <NpcLinks
                  campaignId={campaign.id}
                  mode="gm"
                  pending={unlinkNpc.isPending || setRevealed.isPending}
                  onUnlink={(link) => unlinkNpc.mutate(link.sheetId)}
                  onToggle={(link) => {
                    setNpcError(undefined);
                    setNpcNotice(undefined);
                    setRevealed.mutate({ sheetId: link.sheetId, currentlyRevealed: link.revealed });
                  }}
                />
              </section>
            ) : null}
          </div>

          <section
            className="lg-campaign__section lg-campaign__members"
            aria-labelledby="campaign-members-heading"
          >
            <SectionHeading
              id="campaign-members-heading"
              label={message('campaign.membersHeading')}
              count={campaign.members.length}
            />
            <ul className="lg-campaign__list">
              {campaign.members.map((member) => (
                <MemberRow
                  key={member.userId}
                  campaign={campaign}
                  member={member}
                  onAction={(action) => onMemberAction(member, action)}
                />
              ))}
            </ul>
          </section>
        </div>
      )}

      <Dialog
        open={pending !== null}
        title={dialogTitle(pending)}
        description={dialogMessage(pending)}
        closeLabel={message('common.close')}
        onClose={closePending}
        actions={
          <>
            <Button
              variant="outline"
              label={dialogKeep(pending)}
              disabled={busy}
              onClick={closePending}
            />
            <Button
              variant="danger"
              label={dialogConfirm(pending)}
              loading={busy}
              onClick={confirmPending}
            />
          </>
        }
      />

      {createTarget === undefined ? null : (
        <CreateSheetDialog
          templateId={createTarget.templateId}
          allowedKinds={createTarget.kinds}
          campaignId={campaign.id}
          replaceWarning={campaign.viewerRole === 'player' && hasCharacter}
          onClose={() => setCreateTarget(undefined)}
          onCreated={createAndLink}
        />
      )}
    </>
  );
}

function dialogTitle(pending: Pending): string {
  if (pending?.kind === 'remove') {
    return messageWith('campaign.removeTitle', { name: memberName(pending.member) });
  }
  if (pending?.kind === 'leave') {
    return message('campaign.leaveTitle');
  }
  return message('campaign.deleteTitle');
}

function dialogMessage(pending: Pending): string {
  if (pending?.kind === 'remove') {
    return message('campaign.removeMessage');
  }
  if (pending?.kind === 'leave') {
    return message('campaign.leaveMessage');
  }
  return message('campaign.deleteMessage');
}

function dialogKeep(pending: Pending): string {
  if (pending?.kind === 'remove') {
    return message('campaign.keepMember');
  }
  if (pending?.kind === 'leave') {
    return message('campaign.keepMe');
  }
  return message('campaign.keepCampaign');
}

function dialogConfirm(pending: Pending): string {
  if (pending?.kind === 'remove') {
    return message('campaign.removeConfirm');
  }
  if (pending?.kind === 'leave') {
    return message('campaign.leaveConfirm');
  }
  return message('campaign.deleteConfirm');
}

export function CampaignScreen() {
  const { id = '' } = useParams();
  const campaign = useCampaign(id);
  useTrailName('campaign', id, campaign.data?.name);

  if (campaign.isPending) {
    return <LoadingState label={message('campaign.loading')} />;
  }

  if (campaign.isError) {
    const notFound = failureKind(campaign.error) === 'campaignNotFound';
    return (
      <div className="lg-campaign__failure">
        <ErrorState
          message={notFound ? message('campaign.notFound') : failureCopy(campaign.error)}
        />
        <Link className="lg-campaign__link" to="/campaigns">
          {message('campaign.back')}
        </Link>
      </div>
    );
  }

  return (
    <>
      <div className="lg-campaign">
        <CampaignBody key={campaign.data.id} campaign={campaign.data} />
      </div>
      <CampaignChat key={campaign.data.id} campaignId={campaign.data.id} />
    </>
  );
}
