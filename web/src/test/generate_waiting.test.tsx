import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, screen } from '@testing-library/react';
import { POLL_INTERVAL_MS, WAIT_LIMIT_MS } from '../generate/generation_flow';
import {
  GENERATION_ID,
  VALID_CONCEPT,
  conceptField,
  countOf,
  fail,
  generateButton,
  ok,
  planWith,
  renderGenerate,
} from './generate_fixtures';
import { TEMPLATE_ID } from './sheet_fixtures';

const NOW = Date.parse('2026-12-23T12:00:00Z');
const STILL_WORKING_HEADING = 'Still working after 2 minutes';
const LIVE_STARTED = 'Generation started.';
const LIVE_STILL_WORKING = 'Still working.';
const HELP_TEXT = "Usually under a minute. You can leave: we'll keep it ready.";
const WAITING_LABEL = 'Generating your character…';
const TIMED_OUT_BODY =
  "Your character is still being made. Check again now, or leave: we'll keep it ready.";
const FAILURE_COPY = /We couldn't generate it/;
const ALREADY_SAVED = 'This character is already in your sheets.';
const DRAFT_GONE_COPY = 'That draft is no longer available.';
const SERVER_ERROR_COPY = 'The server had a problem. Try again in a moment.';

async function advance(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

function generation(status: string, extra: Record<string, unknown> = {}) {
  return ok({
    id: GENERATION_ID,
    status,
    kind: 'character',
    template_id: TEMPLATE_ID,
    concept: VALID_CONCEPT,
    ...extra,
  });
}

function pollPath() {
  return `GET /generations/${GENERATION_ID}`;
}

async function submit(routes: Parameters<typeof renderGenerate>[0]) {
  const fake = renderGenerate({
    'POST /generations': ok({ id: GENERATION_ID }, 202),
    ...routes,
  });
  await advance(0);
  fireEvent.change(conceptField(), { target: { value: VALID_CONCEPT } });
  fireEvent.click(generateButton());
  await advance(0);
  return fake;
}

async function resume(routes: Parameters<typeof renderGenerate>[0]) {
  const fake = renderGenerate({
    'GET /me/plan': ok(planWith({ active_generation_id: GENERATION_ID })),
    ...routes,
  });
  await vi.waitFor(() => expect(screen.getByRole('button', { name: 'Open' })).toBeInTheDocument());
  fireEvent.click(screen.getByRole('button', { name: 'Open' }));
  await advance(0);
  return fake;
}

function liveRegion(text: string) {
  return screen.getByText(text);
}

describe('generate waiting view (LGN-674, fake timers)', () => {
  beforeEach(() => {
    vi.useFakeTimers({
      toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date'],
    });
    vi.setSystemTime(NOW);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('Happy path: a submitted concept shows the card, the label, 0:00 and the help text', async () => {
    await submit({ [pollPath()]: generation('running') });

    expect(screen.getByText('Your concept')).toBeInTheDocument();
    expect(screen.getByText(VALID_CONCEPT)).toBeInTheDocument();
    expect(screen.getByText(WAITING_LABEL)).toBeInTheDocument();
    expect(screen.getByText('0:00')).toBeInTheDocument();
    expect(screen.getByText(HELP_TEXT)).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'Back to catalog' }).length).toBeGreaterThan(0);
  });

  it('Happy path: the elapsed time counts from the submit in this visit', async () => {
    await submit({ [pollPath()]: generation('running') });

    await advance(24_000);

    expect(screen.getByText('0:24')).toBeInTheDocument();
  });

  it('Happy path: the progress bar is labelled and exposes no value', async () => {
    await submit({ [pollPath()]: generation('running') });

    const bar = screen.getByRole('progressbar', { name: WAITING_LABEL });
    expect(bar).not.toHaveAttribute('aria-valuenow');
  });

  it('Edge: a resumed generation counts the elapsed time from its created_at', async () => {
    const createdAt = new Date(NOW - 30_000).toISOString();
    await resume({ [pollPath()]: generation('running', { created_at: createdAt }) });

    expect(screen.getByText('0:30')).toBeInTheDocument();
  });

  it('Edge: a resumed generation keeps m:ss past ten minutes', async () => {
    const createdAt = new Date(NOW - 615_000).toISOString();
    await resume({ [pollPath()]: generation('running', { created_at: createdAt }) });

    expect(screen.getByText('10:15')).toBeInTheDocument();
  });

  it('Edge: a created_at in the future is ignored and the clock starts at the resume', async () => {
    const createdAt = new Date(NOW + 60_000).toISOString();
    await resume({ [pollPath()]: generation('running', { created_at: createdAt }) });

    expect(screen.getByText('0:00')).toBeInTheDocument();
  });

  it('Edge: a created_at that does not parse is ignored and the clock starts at the resume', async () => {
    await resume({ [pollPath()]: generation('running', { created_at: 'not a time' }) });

    expect(screen.getByText('0:00')).toBeInTheDocument();
  });

  it('Edge: a resumed generation without a concept shows no concept card', async () => {
    await resume({ [pollPath()]: generation('running', { concept: undefined }) });

    expect(screen.queryByText('Your concept')).toBeNull();
    expect(screen.getByText(WAITING_LABEL)).toBeInTheDocument();
  });

  it('Edge: a resumed generation shows its concept from the API as plain text', async () => {
    const markup = '<b>Bold</b> ranger of the north';
    await resume({ [pollPath()]: generation('running', { concept: markup }) });

    expect(screen.getByText(markup)).toBeInTheDocument();
    expect(document.querySelector('b')).toBeNull();
  });

  it('Edge: the live region announces the start but not the ticking time', async () => {
    await submit({ [pollPath()]: generation('running') });

    const announcement = liveRegion(LIVE_STARTED);
    expect(announcement).toHaveAttribute('aria-live', 'polite');

    await advance(5_000);

    expect(announcement.textContent).toBe(LIVE_STARTED);
    expect(screen.getByText('0:05')).not.toHaveAttribute('aria-live');
  });

  it('Happy path: at the limit the screen says it is still working and offers Check again', async () => {
    await submit({ [pollPath()]: generation('running') });

    await advance(WAIT_LIMIT_MS);

    expect(screen.getByRole('heading', { name: STILL_WORKING_HEADING })).toBeInTheDocument();
    expect(screen.getByText(TIMED_OUT_BODY)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Check again' })).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'Back to catalog' }).length).toBeGreaterThan(0);
    expect(screen.queryByRole('progressbar')).toBeNull();
    expect(liveRegion(LIVE_STILL_WORKING)).toHaveAttribute('aria-live', 'polite');
  });

  it('Edge: the timed-out view keeps the concept card', async () => {
    await submit({ [pollPath()]: generation('running') });

    await advance(WAIT_LIMIT_MS);

    expect(screen.getByText('Your concept')).toBeInTheDocument();
    expect(screen.getByText(VALID_CONCEPT)).toBeInTheDocument();
  });

  it('Edge: a completion arriving exactly at the limit is reviewed, not timed out', async () => {
    const startedAt = Date.now();
    await submit({
      [pollPath()]: () =>
        Date.now() - startedAt >= WAIT_LIMIT_MS
          ? generation('succeeded', { values: {} })
          : generation('running'),
    });

    await advance(WAIT_LIMIT_MS);

    expect(screen.getByRole('heading', { name: 'Review your character' })).toBeInTheDocument();
    expect(screen.queryByText(STILL_WORKING_HEADING)).toBeNull();
  });

  it('Happy path: Check again polls at once and keeps waiting while the job runs', async () => {
    const fake = await submit({ [pollPath()]: generation('running') });
    await advance(WAIT_LIMIT_MS);
    const before = countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`);

    fireEvent.click(screen.getByRole('button', { name: 'Check again' }));
    await advance(0);

    expect(countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`)).toBe(before + 1);
    expect(screen.getByText(WAITING_LABEL)).toBeInTheDocument();
    expect(screen.queryByText(STILL_WORKING_HEADING)).toBeNull();
  });

  it('Edge: Check again starts a new 120 s limit, so the next give-up is a full window away', async () => {
    await submit({ [pollPath()]: generation('running') });
    await advance(WAIT_LIMIT_MS);
    fireEvent.click(screen.getByRole('button', { name: 'Check again' }));
    await advance(0);

    await advance(WAIT_LIMIT_MS - POLL_INTERVAL_MS);
    expect(screen.queryByRole('heading', { name: STILL_WORKING_HEADING })).toBeNull();

    await advance(POLL_INTERVAL_MS);
    expect(screen.getByRole('heading', { name: STILL_WORKING_HEADING })).toBeInTheDocument();
  });

  it('Happy path: Check again leads to the review when the generation has succeeded', async () => {
    let status = 'running';
    await submit({ [pollPath()]: () => generation(status, { values: {} }) });
    await advance(WAIT_LIMIT_MS);

    status = 'succeeded';
    fireEvent.click(screen.getByRole('button', { name: 'Check again' }));
    await advance(0);

    expect(screen.getByRole('heading', { name: 'Review your character' })).toBeInTheDocument();
  });

  it('Error: Check again leads to the failure view when the generation has failed', async () => {
    let status = 'running';
    await submit({ [pollPath()]: () => generation(status) });
    await advance(WAIT_LIMIT_MS);

    status = 'failed';
    fireEvent.click(screen.getByRole('button', { name: 'Check again' }));
    await advance(0);

    expect(screen.getByText(FAILURE_COPY)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Check again' })).toBeNull();
  });

  it('Edge: Check again shows already saved when the generation was accepted', async () => {
    let status = 'running';
    await submit({ [pollPath()]: () => generation(status) });
    await advance(WAIT_LIMIT_MS);

    status = 'accepted';
    fireEvent.click(screen.getByRole('button', { name: 'Check again' }));
    await advance(0);

    expect(screen.getByText(ALREADY_SAVED)).toBeInTheDocument();
  });

  it('Error: a failure while waiting replaces the wait with the failure view and stops the clock', async () => {
    let status = 'running';
    await submit({ [pollPath()]: () => generation(status) });
    await advance(10_000);

    status = 'failed';
    await advance(POLL_INTERVAL_MS);

    expect(screen.getByText(FAILURE_COPY)).toBeInTheDocument();
    expect(screen.queryByRole('progressbar')).toBeNull();
    expect(screen.queryByText(/^\d+:\d{2}$/)).toBeNull();
  });

  it('Error: a failed poll while waiting stops the wait and shows the error view', async () => {
    let broken = false;
    await submit({
      [pollPath()]: () => (broken ? fail('INTERNAL', 500) : generation('running')),
    });

    broken = true;
    await advance(POLL_INTERVAL_MS);

    expect(screen.queryByRole('progressbar')).toBeNull();
    expect(screen.queryByText(WAITING_LABEL)).toBeNull();
  });

  it('Happy path: a transient poll failure keeps the card and the clock and offers Check again first', async () => {
    let broken = false;
    await submit({
      [pollPath()]: () => (broken ? fail('INTERNAL_ERROR', 500) : generation('running')),
    });
    await advance(10_000);

    broken = true;
    await advance(POLL_INTERVAL_MS);

    expect(screen.getByText(VALID_CONCEPT)).toBeInTheDocument();
    expect(screen.getByText('0:15')).toBeInTheDocument();
    expect(screen.getByText(SERVER_ERROR_COPY)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Check again' })).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'Back to catalog' }).length).toBeGreaterThan(0);
  });

  it('Edge: Check again after a transient failure polls at once and shows the review when it succeeded', async () => {
    let broken = true;
    let status = 'running';
    const fake = await submit({
      [pollPath()]: () =>
        broken ? fail('INTERNAL_ERROR', 500) : generation(status, { values: {} }),
    });
    const before = countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`);

    broken = false;
    status = 'succeeded';
    fireEvent.click(screen.getByRole('button', { name: 'Check again' }));
    await advance(0);

    expect(countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`)).toBe(before + 1);
    expect(screen.getByRole('heading', { name: 'Review your character' })).toBeInTheDocument();
  });

  it('Error: a poll refused as forbidden shows the error with Back to catalog only', async () => {
    let broken = false;
    await submit({
      [pollPath()]: () => (broken ? fail('FORBIDDEN', 403) : generation('running')),
    });

    broken = true;
    await advance(POLL_INTERVAL_MS);

    expect(screen.queryByRole('button', { name: 'Check again' })).toBeNull();
    expect(screen.queryByText(WAITING_LABEL)).toBeNull();
    expect(screen.getAllByRole('link', { name: 'Back to catalog' }).length).toBeGreaterThan(0);
  });

  it('Error: a draft gone while waiting returns to the concept step with one notice and refreshes the plan', async () => {
    let gone = false;
    const fake = await submit({
      [pollPath()]: () => (gone ? fail('NOT_FOUND', 404) : generation('running')),
    });
    const plansBefore = countOf(fake.requests, 'GET', '/me/plan');

    gone = true;
    await advance(POLL_INTERVAL_MS);
    const polls = countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`);
    await advance(POLL_INTERVAL_MS * 3);

    expect(screen.getAllByText(DRAFT_GONE_COPY)).toHaveLength(1);
    expect(conceptField()).toBeInTheDocument();
    expect(screen.queryByText(WAITING_LABEL)).toBeNull();
    expect(countOf(fake.requests, 'GET', '/me/plan')).toBeGreaterThan(plansBefore);
    expect(countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`)).toBe(polls);
  });

  it('Edge: a handed-over generation that is gone resumes on the concept step with the notice and keeps no wait', async () => {
    const fake = renderGenerate(
      {
        [pollPath()]: fail('NOT_FOUND', 404),
      },
      { generationId: GENERATION_ID },
    );
    await advance(0);

    expect(screen.getAllByText(DRAFT_GONE_COPY)).toHaveLength(1);
    expect(conceptField()).toBeInTheDocument();
    expect(screen.queryByText(WAITING_LABEL)).toBeNull();
    expect(countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`)).toBe(1);
  });

  it('Edge: leaving the waiting screen stops the polls and the clock', async () => {
    const fake = await submit({ [pollPath()]: generation('running') });
    await advance(POLL_INTERVAL_MS);
    fireEvent.click(screen.getAllByRole('link', { name: 'Back to catalog' }).at(-1) as HTMLElement);
    await advance(0);
    const polls = countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`);

    await advance(WAIT_LIMIT_MS);

    expect(countOf(fake.requests, 'GET', `/generations/${GENERATION_ID}`)).toBe(polls);
  });
});
