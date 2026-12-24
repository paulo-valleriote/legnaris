import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { act, screen } from '@testing-library/react';
import { renderApp } from './render';
import { setViewportWidth } from './match_media';

const here = path.dirname(fileURLToPath(import.meta.url));

describe('application shell responsiveness', () => {
  it('Happy path: both regions render at desktop width', () => {
    setViewportWidth(1280);
    renderApp('/');

    expect(screen.getByRole('navigation', { name: 'Primary' })).toBeInTheDocument();
    expect(screen.getByRole('main')).toBeInTheDocument();
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('Edge: at a narrow viewport the navigation stays visible and both regions remain', () => {
    setViewportWidth(600);
    renderApp('/');

    expect(screen.getByRole('navigation', { name: 'Primary' })).toBeInTheDocument();
    expect(screen.getByRole('main')).toBeInTheDocument();
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('Edge: narrowing after render keeps the same two regions, with no third', () => {
    setViewportWidth(1280);
    renderApp('/');
    expect(screen.getByRole('main')).toBeInTheDocument();

    act(() => {
      setViewportWidth(600);
    });

    expect(screen.getByRole('navigation', { name: 'Primary' })).toBeInTheDocument();
    expect(screen.getByRole('main')).toBeInTheDocument();
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('Edge: the shell is one column at every width, so the bar and the content never overlap', () => {
    const css = readFileSync(path.resolve(here, '../shell/shell.css'), 'utf8');
    const shell = css.match(/\.lg-shell\s*\{([\s\S]*?)\}/)?.[1] ?? '';

    expect(shell).toContain('grid-template-columns: minmax(0, 1fr)');
    expect(shell).not.toContain('--lg-size-nav-min');
  });
});
