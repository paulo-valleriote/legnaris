import { useEffect, useState } from 'react';
import { SHEETS_PATH } from '../app/routes';
import { generationCopy, message } from '../l10n/strings';
import type { SheetKind } from '../api/models/plan';
import { Button } from '../ui/button';
import { Notice } from '../ui/notice';

export function formatElapsed(ms: number): string {
  const total = Math.floor(Math.max(0, ms) / 1000);
  const minutes = Math.floor(total / 60);
  const seconds = String(total % 60).padStart(2, '0');
  return `${minutes}:${seconds}`;
}

function useElapsed(since: number): string {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1_000);
    return () => clearInterval(timer);
  }, []);
  return formatElapsed(now - since);
}

export function ConceptCard({
  concept,
  label = message('generate.yourConcept'),
}: {
  readonly concept: string | undefined;
  readonly label?: string;
}) {
  if (concept === undefined || concept.trim() === '') {
    return null;
  }
  return (
    <div className="lg-waiting__concept">
      <p className="lg-waiting__concept-label">{label}</p>
      <p className="lg-waiting__concept-text">{concept}</p>
    </div>
  );
}

export function WaitingView({
  kind,
  concept,
  since,
}: {
  readonly kind: SheetKind;
  readonly concept: string | undefined;
  readonly since: number;
}) {
  const elapsed = useElapsed(since);
  const label = generationCopy('generate.generating', kind);
  return (
    <section className="lg-waiting">
      <ConceptCard concept={concept} />
      <div className="lg-waiting__progress">
        <div className="lg-waiting__row">
          <p className="lg-waiting__label">{label}</p>
          <span className="lg-waiting__elapsed">{elapsed}</span>
        </div>
        <div className="lg-waiting__track" role="progressbar" aria-label={label}>
          <div className="lg-waiting__bar" />
        </div>
        <p className="lg-waiting__help">{message('generate.progressHelp')}</p>
      </div>
      <div className="lg-generate__actions">
        <Button variant="ghost" label={message('generate.backToSheets')} to={SHEETS_PATH} />
      </div>
    </section>
  );
}

export function PollErrorView({
  concept,
  since,
  copy,
  onCheckAgain,
}: {
  readonly concept: string | undefined;
  readonly since: number;
  readonly copy: string;
  readonly onCheckAgain: () => void;
}) {
  const elapsed = useElapsed(since);
  return (
    <section className="lg-waiting">
      <ConceptCard concept={concept} />
      <div className="lg-waiting__progress">
        <div className="lg-waiting__row">
          <span className="lg-waiting__elapsed">{elapsed}</span>
        </div>
        <Notice tone="danger" live="polite">
          {copy}
        </Notice>
      </div>
      <div className="lg-generate__actions">
        <Button variant="primary" label={message('generate.checkAgain')} onClick={onCheckAgain} />
        <Button variant="ghost" label={message('generate.backToSheets')} to={SHEETS_PATH} />
      </div>
    </section>
  );
}

export function TimedOutView({
  kind,
  concept,
  onCheckAgain,
}: {
  readonly kind: SheetKind;
  readonly concept: string | undefined;
  readonly onCheckAgain: () => void;
}) {
  return (
    <section className="lg-waiting">
      <ConceptCard concept={concept} />
      <div className="lg-waiting__progress">
        <h2 className="lg-waiting__heading">{message('generate.stillWorkingTitle')}</h2>
        <p className="lg-waiting__help">{generationCopy('generate.stillWorkingBody', kind)}</p>
      </div>
      <div className="lg-generate__actions">
        <Button variant="primary" label={message('generate.checkAgain')} onClick={onCheckAgain} />
        <Button variant="ghost" label={message('generate.backToSheets')} to={SHEETS_PATH} />
      </div>
    </section>
  );
}
