import { createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { message } from '../l10n/strings';
import { BackIcon } from './icons';

export const PageTrailContext = createContext(false);

export interface PageHeaderProps {
  title: string;
  titleId?: string;
  backTo?: string;
  backLabel?: string;
  meta?: ReactNode;
  actions?: ReactNode;
  id?: string;
  className?: string;
  inTrail?: boolean;
}

export function PageHeader({
  title,
  titleId,
  backTo,
  backLabel,
  meta,
  actions,
  id,
  className,
  inTrail = false,
}: PageHeaderProps) {
  const hosted = useContext(PageTrailContext);
  const back = backLabel ?? message('common.back');
  const classes =
    className === undefined || className === '' ? 'lg-page-header' : `lg-page-header ${className}`;
  const metaRow = meta === undefined ? null : <div className="lg-page-header__meta">{meta}</div>;

  if (inTrail && hosted) {
    if (metaRow === null && actions === undefined) {
      return null;
    }
    return (
      <header className={`${classes} lg-page-header--in-trail`} id={id}>
        {metaRow}
        {actions === undefined ? null : <div className="lg-page-header__actions">{actions}</div>}
      </header>
    );
  }

  return (
    <header className={classes} id={id}>
      <div className="lg-page-header__main">
        {backTo === undefined ? null : (
          <Link className="lg-page-header__back" to={backTo} aria-label={back} title={back}>
            <BackIcon />
          </Link>
        )}
        <div className="lg-page-header__titles">
          <h1 className="lg-page-header__title" id={titleId}>
            {title}
          </h1>
          {metaRow}
        </div>
      </div>
      {actions === undefined ? null : <div className="lg-page-header__actions">{actions}</div>}
    </header>
  );
}
