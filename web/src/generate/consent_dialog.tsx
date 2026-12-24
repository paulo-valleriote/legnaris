import { useId, useState } from 'react';
import { PrivacyDialog } from '../legal/privacy_dialog';
import { message } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import type { ConsentDisclosure, ConsentPoint } from './llm_consent';

function PointList({ points }: { readonly points: readonly ConsentPoint[] }) {
  return (
    <dl className="lg-generate__consent-points">
      {points.map((point) => (
        <div className="lg-generate__consent-point" key={point.heading}>
          <dt>{point.heading}</dt>
          <dd>{point.body}</dd>
        </div>
      ))}
    </dl>
  );
}

export function ConsentDialog({
  open,
  disclosure,
  busy,
  error,
  onAccept,
  onDecline,
}: {
  readonly open: boolean;
  readonly disclosure: ConsentDisclosure;
  readonly busy: boolean;
  readonly error: string | undefined;
  readonly onAccept: () => void;
  readonly onDecline: () => void;
}) {
  const [privacyOpen, setPrivacyOpen] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const detailsId = useId();

  return (
    <>
      <Dialog
        open={open}
        title={disclosure.title}
        onClose={onDecline}
        actions={
          <>
            <Button variant="secondary" label={message('common.notNow')} onClick={onDecline} />
            <Button
              variant="primary"
              label={disclosure.acceptLabel}
              loading={busy}
              onClick={onAccept}
            />
          </>
        }
      >
        <div className="lg-generate__consent">
          <p className="lg-generate__consent-intro">{disclosure.intro}</p>
          <PointList points={disclosure.summary} />
          <Button
            variant="ghost"
            label={
              expanded
                ? message('generate.consentHideDetails')
                : message('generate.consentShowDetails')
            }
            ariaExpanded={expanded}
            ariaControls={detailsId}
            onClick={() => setExpanded((current) => !current)}
          />
          <div id={detailsId} hidden={!expanded}>
            <PointList points={disclosure.points} />
          </div>
          <Button
            variant="ghost"
            label={disclosure.detailsLinkText}
            ariaHasPopup="dialog"
            onClick={() => setPrivacyOpen(true)}
          />
          {error !== undefined && (
            <p role="alert" className="lg-generate__error">
              {error}
            </p>
          )}
        </div>
      </Dialog>
      {open && privacyOpen ? <PrivacyDialog onClose={() => setPrivacyOpen(false)} /> : null}
    </>
  );
}
