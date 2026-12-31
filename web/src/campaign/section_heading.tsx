import { message } from '../l10n/strings';
import { LoadingState } from '../ui/state';

export function SectionHeading({
  id,
  label,
  count,
}: {
  id: string;
  label: string;
  count?: number;
}) {
  const shown = count !== undefined && count > 0;
  return (
    <h2 className="lg-campaign__heading" id={id} aria-label={shown ? `${label} (${count})` : label}>
      <span aria-hidden="true">{label}</span>
      {shown ? (
        <span className="lg-campaign__count" aria-hidden="true">
          {count}
        </span>
      ) : null}
    </h2>
  );
}

export function ListLoading() {
  return <LoadingState label={message('campaign.listLoading')} />;
}
