import { useEffect, useLayoutEffect } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { UseQueryResult } from '@tanstack/react-query';
import { useLocation, useMatch, useParams } from 'react-router-dom';
import { failureCopy, failureKind } from '../api/error_mapper';
import type { TemplateDetail } from '../api/models/template';
import type { Sheet } from '../api/models/sheet';
import { useApiClient } from '../app/providers';
import { templateDetailKey } from '../catalog/queries';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { PageHeader } from '../ui/page_header';
import { useTrailName } from '../shell/trail_names';
import { TemplateName } from '../catalog/template_name';
import { ReadOnlySheet } from '../sheet/read_only_sheet';
import { SheetCampaignButton } from '../sheet/sheet_campaign_button';
import { ErrorState, LoadingState } from '../ui/state';
import { CampaignChat } from '../chat/chat_panel';
import { CAMPAIGN_NPC_PATH } from '../app/routes';
import type { GmSheetSnapshot } from './campaign_queries';
import {
  campaignSheetsKey,
  npcLinksKey,
  useCampaign,
  useNpcSheet,
  useGmSheet,
} from './campaign_queries';
import './campaign.css';

export function CampaignSheetRoute() {
  const { id = '' } = useParams();
  const { pathname } = useLocation();
  const npc = useMatch(CAMPAIGN_NPC_PATH) !== null;

  useLayoutEffect(() => {
    window.scrollTo?.(0, 0);
  }, [pathname]);

  return (
    <>
      {npc ? <GmNpcSheetScreen /> : <GmSheetScreen />}
      <CampaignChat key={id} campaignId={id} />
    </>
  );
}

function useSheetTemplate(templateId: string | undefined) {
  const client = useApiClient();

  return useQuery({
    queryKey: templateDetailKey(templateId ?? ''),
    queryFn: () => client.getTemplate(templateId ?? ''),
    enabled: templateId !== undefined,
    retry: false,
  });
}

function SheetBody({
  template,
  sheet,
}: {
  readonly template: UseQueryResult<TemplateDetail, Error>;
  readonly sheet: Sheet;
}) {
  if (template.isError) {
    return <ErrorState message={failureCopy(template.error)} />;
  }
  if (template.data === undefined) {
    return <LoadingState label={message('gm.loading')} />;
  }

  return <ReadOnlySheet sheet={sheet} template={template.data} />;
}

export function GmSheetScreen() {
  const { id = '', sheetId = '' } = useParams();
  const campaign = useCampaign(id);
  useTrailName('campaign', id, campaign.data?.name);

  return <GmSheetContent campaignId={id} sheetId={sheetId} />;
}

function GmSheetContent({
  campaignId,
  sheetId,
}: {
  readonly campaignId: string;
  readonly sheetId: string;
}) {
  const sheet = useGmSheet(campaignId, sheetId);
  const queryClient = useQueryClient();
  const unavailable = sheet.isError && failureKind(sheet.error) === 'notFound';

  useEffect(() => {
    if (unavailable) {
      void queryClient.invalidateQueries({ queryKey: campaignSheetsKey(campaignId) });
    }
  }, [campaignId, queryClient, unavailable]);

  return (
    <GmSheetPage
      sheetId={sheetId}
      heading={message('gm.heading')}
      sheet={sheet}
      unavailable={unavailable ? message('gm.sheetUnavailable') : undefined}
    />
  );
}

export function GmNpcSheetScreen() {
  const { id = '', sheetId = '' } = useParams();
  const campaign = useCampaign(id);
  useTrailName('campaign', id, campaign.data?.name);

  if (campaign.isPending) {
    return <LoadingState label={message('gm.loading')} />;
  }
  if (campaign.isError) {
    return <ErrorState message={failureCopy(campaign.error)} />;
  }
  if (campaign.data.viewerRole !== 'gm') {
    return (
      <div className="lg-campaign">
        <PageHeader title={message('campaign.npcLinkLabel')} inTrail />
        <ErrorState message={message('gm.npcNoAccess')} />
      </div>
    );
  }
  return <GmNpcSheetContent campaignId={id} sheetId={sheetId} />;
}

function GmNpcSheetContent({
  campaignId,
  sheetId,
}: {
  readonly campaignId: string;
  readonly sheetId: string;
}) {
  const sheet = useNpcSheet(campaignId, sheetId);
  const queryClient = useQueryClient();
  const unavailable = sheet.isError && failureKind(sheet.error) === 'notFound';

  useEffect(() => {
    if (unavailable) {
      void queryClient.invalidateQueries({ queryKey: npcLinksKey(campaignId) });
    }
  }, [campaignId, queryClient, unavailable]);

  return (
    <GmSheetPage
      sheetId={sheetId}
      heading={message('gm.npcHeading')}
      sheet={sheet}
      unavailable={unavailable ? message('gm.npcUnavailable') : undefined}
    />
  );
}

interface GmSheetPageProps {
  readonly sheetId: string;
  readonly heading: string;
  readonly sheet: UseQueryResult<GmSheetSnapshot, Error>;
  readonly unavailable?: string | undefined;
}

function GmSheetPage({ sheetId, heading, sheet, unavailable }: GmSheetPageProps) {
  const templateId = sheet.data?.sheet.templateId;
  const template = useSheetTemplate(templateId);
  useTrailName('sheet', sheetId, sheet.data?.sheet.name);
  const templateLabel =
    templateId === undefined ? undefined : (
      <span>
        {message('gm.templatePrefix')}
        <TemplateName
          name={template.data?.name ?? templateId}
          notice={template.data?.gameSystem?.notice}
        />
      </span>
    );

  return (
    <div className="lg-campaign">
      <PageHeader
        title={unavailable === undefined ? (sheet.data?.sheet.name ?? heading) : heading}
        inTrail
        meta={templateLabel === undefined ? undefined : <span>{templateLabel}</span>}
        actions={
          <>
            <SheetCampaignButton sheetId={sheet.data?.sheet.id} />
            <Button
              variant="outline"
              size="sm"
              label={sheet.isFetching ? message('gm.refreshing') : message('gm.refresh')}
              loading={sheet.isFetching}
              onClick={() => void sheet.refetch()}
            />
          </>
        }
      />
      {sheet.isPending ? <LoadingState label={message('gm.loading')} /> : null}
      {unavailable ? (
        <ErrorState message={unavailable} />
      ) : sheet.isError ? (
        <ErrorState message={failureCopy(sheet.error)} />
      ) : null}
      {sheet.data === undefined || unavailable ? null : (
        <>
          <p className="lg-campaign__caption">{message('gm.caption')}</p>
          <SheetBody key={sheet.data.sheet.id} template={template} sheet={sheet.data.sheet} />
        </>
      )}
    </div>
  );
}
