import { useCompactNav } from './compact_nav';
import { TrailBar } from './trail_bar';
import { useSessionNav } from './session_nav';

export function TopNav() {
  const compact = useCompactNav();
  const session = useSessionNav();
  return <TrailBar key={compact ? 'phone' : 'wide'} session={session} compact={compact} />;
}
