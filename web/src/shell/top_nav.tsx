import { PhoneNav } from './phone_nav';
import { useCompactNav } from './compact_nav';
import { TrailBar } from './trail_bar';

export function TopNav() {
  const compact = useCompactNav();
  return compact ? <PhoneNav /> : <TrailBar />;
}
