import type { ReactNode } from 'react';
import { NavLink, useNavigate } from 'react-router-dom';
import { leaveIsGuarded, requestLeave } from './leave_guard';

interface NavEntryProps {
  readonly path: string;
  readonly className: string;
  readonly onActivate?: () => void;
  readonly children: ReactNode;
}

export function NavEntry({ path, className, onActivate, children }: NavEntryProps) {
  const navigate = useNavigate();

  return (
    <NavLink
      className={className}
      to={path}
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
