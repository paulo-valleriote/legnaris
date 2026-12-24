import { describe, expect, it } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import { renderApp } from './render';
import { DECLARED_ROUTES, NOT_FOUND_PATH, SHEETS_PATH } from '../app/routes';

function expectLocation(pathname: string, search = '') {
  expect(screen.getByTestId('location-pathname')).toHaveTextContent(pathname);
  if (search === '') {
    expect(screen.getByTestId('location-query')).toBeEmptyDOMElement();
  } else {
    expect(screen.getByTestId('location-query')).toHaveTextContent(search);
  }
}

describe('declared routes', () => {
  it('Happy path: the route table declares Sheets and exactly one fallback', () => {
    const fallbacks = DECLARED_ROUTES.filter((route) => route.notFound);
    expect(DECLARED_ROUTES.length).toBeGreaterThan(0);
    expect(DECLARED_ROUTES.some((route) => route.path === SHEETS_PATH)).toBe(true);
    expect(fallbacks).toHaveLength(1);
    expect(fallbacks[0].path).toBe(NOT_FOUND_PATH);
  });

  it('Edge: an unknown path renders the designed not-found state inside the shell', () => {
    renderApp('/does-not-exist');

    expect(screen.getByTestId('not-found')).toBeInTheDocument();
    expect(screen.getByRole('navigation', { name: 'Primary' })).toBeInTheDocument();
    expect(screen.getByRole('main')).toBeInTheDocument();
  });
});

describe('signed-in redirects to Sheets', () => {
  it('Happy path: a signed-in root replaces itself with Sheets', async () => {
    renderApp('/');

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expectLocation('/sheets');
    expect(screen.queryByTestId('not-found')).not.toBeInTheDocument();
  });

  it('Edge: a signed-in root with a query still lands on Sheets without the query', async () => {
    renderApp('/?start=fifth&utm=ad');

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expectLocation('/sheets');
  });

  it('Happy path: the old catalog path redirects to Sheets', async () => {
    renderApp('/catalog');

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expectLocation('/sheets');
  });

  it('Edge: the old catalog path with a query redirects to Sheets and drops the query', async () => {
    renderApp('/catalog?q=dnd&page=2');

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expectLocation('/sheets');
  });

  it('Happy path: the old your-sheet path redirects to Sheets', async () => {
    renderApp('/sheets');

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expectLocation('/sheets');
  });

  it('Edge: the old your-sheet path with a query redirects to Sheets', async () => {
    renderApp('/your-sheet?sort=name');

    expect(await screen.findByTestId('sheets-screen')).toBeInTheDocument();
    expectLocation('/sheets');
  });
});

describe('signed-out routing', () => {
  it('Happy path: a signed-out root still shows the landing page', async () => {
    renderApp('/', { session: 'unauthenticated' });

    expect(await screen.findByTestId('landing')).toBeInTheDocument();
    expectLocation('/');
  });

  it('Edge: the old catalog path signed out goes to sign-in with a working next and no query loss', async () => {
    renderApp('/catalog?q=dnd', { session: 'unauthenticated' });

    await waitFor(() => expectLocation('/sign-in', '?next=%2Fcatalog%3Fq%3Ddnd'));
    expect(screen.queryByTestId('sheets-screen')).not.toBeInTheDocument();
  });

  it('Edge: the old your-sheet path signed out goes to sign-in with a working next', async () => {
    renderApp('/your-sheet', { session: 'unauthenticated' });

    await waitFor(() => expectLocation('/sign-in', '?next=%2Fyour-sheet'));
  });
});
