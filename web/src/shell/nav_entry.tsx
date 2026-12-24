import type { ReactNode } from 'react';
import { NavLink, useNavigate } from 'react-router-dom';
import { leaveIsGuarded, requestLeave } from './leave_guard';

interface NavEntryProps {
  readonly path: string;
  readonly className: string;
  readonly onActivate?: () => void;
  readonly title?: string;
  readonly ariaLabel?: string;
  readonly children: ReactNode;
}

export function NavEntry({
  path,
  className,
  onActivate,
  title,
  ariaLabel,
  children,
}: NavEntryProps) {
  const navigate = useNavigate();

  return (
    <NavLink
      end
      className={className}
      to={path}
      title={title}
      aria-label={ariaLabel}
      onClick={(event) => {
        onActivate?.();
        if (!leaveIsGuarded()) {
          return;
        }
        event.preventDefault();
        requestLeave(() => navigate(path));
      }}
    >
      {children}
    </NavLink>
  );
}
