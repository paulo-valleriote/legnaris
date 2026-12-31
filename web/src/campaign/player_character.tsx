import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { failureCopy } from '../api/error_mapper';
import type { Campaign } from '../api/models/campaign';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Select } from '../ui/select';
import { EmptyState, ErrorState, LoadingState } from '../ui/state';
import { useOwnedCharacterSheets } from './campaign_queries';
import { linkableSheetIds, linkedCharacterSheet } from './campaign_view';
import { updatedText } from './campaigns_screen';
import { ChangeCharacterDialog } from './change_character_dialog';
import { useEligibleTemplates } from './create_sheets_section';
import type { CreateTarget } from './create_sheets_section';
import { NewCharacterButtons } from './new_character_buttons';

const HEADING_ID = 'campaign-character-heading';

export function PlayerCharacter({
  campaign,
  disabled,
  pending,
  error,
  onOpenChooser,
  onLink,
  onUnlink,
  onCreate,
}: {
  campaign: Campaign;
  disabled: boolean;
  pending: boolean;
  error: string | undefined;
  onOpenChooser: () => void;
  onLink: (sheetId: string, done?: () => void) => void;
  onUnlink: (done: () => void) => void;
  onCreate: (target: CreateTarget) => void;
}) {
  const owned = useOwnedCharacterSheets(true);
  const templates = useEligibleTemplates(campaign.templateIds, 'player');
  const [choice, setChoice] = useState('');
  const [changing, setChanging] = useState(false);
  const sheets = owned.data ?? [];
  const linked = linkedCharacterSheet(sheets, campaign.id);
  const names = new Map(sheets.map((sheet) => [sheet.id, sheet.name]));
  const eligible = linkableSheetIds(sheets, campaign);
  const options = eligible.map((id) => ({ value: id, label: names.get(id) ?? id }));
  const selected = eligible.includes(choice) ? choice : '';
  const updated = linked === undefined ? undefined : updatedText(linked.updatedAt);
  const changeRef = useRef<HTMLButtonElement>(null);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const openedRef = useRef(false);
  const unlinked = linked === undefined;
  const close = () => {
    openedRef.current = false;
    setChanging(false);
  };
  if (changing && unlinked) {
    setChanging(false);
  }

  useEffect(() => {
    if (unlinked && openedRef.current) {
      openedRef.current = false;
      headingRef.current?.focus();
    }
  }, [unlinked]);

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (selected !== '') {
      onLink(selected);
    }
  };

  const heading = (
    <h2
      className={linked === undefined ? 'lg-campaign__heading' : 'lg-campaign__meta'}
      id={HEADING_ID}
      ref={headingRef}
      tabIndex={-1}
    >
      {message('campaign.linkHeading')}
    </h2>
  );

  return (
    <section className="lg-campaign__hero" aria-labelledby={HEADING_ID}>
      {linked === undefined ? (
        <>
          {heading}
          {owned.isPending ? <LoadingState label={message('campaign.listLoading')} /> : null}
          {owned.data !== undefined && eligible.length === 0 ? (
            <EmptyState message={message('campaign.noEligibleSheets')} />
          ) : null}
          <div className="lg-campaign__hero-row">
            {eligible.length === 0 ? null : (
              <form className="lg-campaign__hero-link" onSubmit={submit} noValidate>
                <Select
                  label={message('campaign.linkLabel')}
                  id="campaign-character-sheet"
                  value={selected}
                  disabled={disabled || pending}
                  options={[{ value: '', label: message('campaign.chooseSheet') }, ...options]}
                  onChange={setChoice}
                />
                <Button
                  type="submit"
                  label={message('campaign.link')}
                  loading={pending}
                  disabled={disabled || selected === ''}
                />
              </form>
            )}
            {eligible.length === 0 || templates.length === 0 ? null : (
              <span className="lg-campaign__or">{message('campaign.or')}</span>
            )}
            <NewCharacterButtons templates={templates} onOpen={onCreate} />
          </div>
        </>
      ) : (
        <div className="lg-campaign__hero-linked">
          <div className="lg-campaign__hero-title">
            {heading}
            <p className="lg-campaign__hero-name">{linked.name}</p>
            {updated === undefined ? null : <p className="lg-campaign__meta">{updated}</p>}
          </div>
          <Button
            to={`/sheets/${encodeURIComponent(linked.id)}`}
            label={message('sheet.ownOpen')}
            name={messageWith('campaign.openCharacter', { name: linked.name })}
          />
          <Button
            ref={changeRef}
            variant="outline"
            label={message('campaign.changeCharacter')}
            disabled={disabled}
            onClick={() => {
              onOpenChooser();
              openedRef.current = true;
              setChanging(true);
            }}
          />
        </div>
      )}
      {owned.isError ? <ErrorState message={failureCopy(owned.error)} /> : null}
      {error && !changing ? <ErrorState message={error} /> : null}
      {changing ? (
        <ChangeCharacterDialog
          options={options}
          templates={templates}
          disabled={disabled}
          pending={pending}
          error={error}
          onReplace={(sheetId) => onLink(sheetId, close)}
          onUnlink={() => onUnlink(() => setChanging(false))}
          onCreate={(target) => {
            changeRef.current?.focus();
            close();
            onCreate(target);
          }}
          onClose={close}
        />
      ) : null}
    </section>
  );
}
