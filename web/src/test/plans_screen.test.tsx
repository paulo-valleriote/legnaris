import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type * as RouterModule from 'react-router-dom';
import { redirectTo } from '../billing/redirect';
import { failureMessage } from '../api/error_mapper';
import { message, messageWith } from '../l10n/strings';
import { CHECKOUT_CONFIRM_LIMIT_MS } from '../plans/plan_view';
import type { Route } from './billing_transport';
import {
  ACCEPTED,
  CHECKOUT_URL,
  FREE_NEVER_SUBSCRIBED,
  PAID_ACTIVE,
  PORTAL_URL,
  json,
  problem,
  scriptedBilling,
} from './billing_transport';
import { renderApp } from './render';

const navigateSpy = vi.hoisted(() => vi.fn());

vi.mock('../billing/redirect', () => ({ redirectTo: vi.fn() }));

vi.mock('react-router-dom', async (importOriginal) => {
  const actual = await importOriginal<typeof RouterModule>();
  return { ...actual, useNavigate: () => navigateSpy };
});

const ELIGIBLE = {
  ...FREE_NEVER_SUBSCRIBED,
  plan: 'paid',
  subscription_status: 'active',
  refund_eligible: true,
};

function deferredRoute() {
  let settle: (response: { status: number; body: string }) => void = () => undefined;
  const pending = new Promise<{ status: number; body: string }>((resolve) => {
    settle = resolve;
  });
  return { route: pending, settle };
}

beforeEach(() => {
  vi.mocked(redirectTo).mockClear();
  navigateSpy.mockClear();
});

describe('plans screen: checkout (LGN-215)', () => {
  it('Happy path: a free account sees its current Plan and subscribing redirects to the provider page', async () => {
    const script = scriptedBilling({
      plans: [json(FREE_NEVER_SUBSCRIBED)],
      checkout: json({ url: CHECKOUT_URL, expires_at: '2026-11-17T10:00:00Z' }),
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    expect(
      await screen.findByText(messageWith('plans.current', { plan: message('account.planFree') })),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: message('plans.subscribe') }));

    expect(script.posts('/billing/checkout')).toHaveLength(1);
    expect(script.posts('/billing/checkout')[0]?.body).toBeUndefined();
    expect(redirectTo).toHaveBeenCalledWith(CHECKOUT_URL);
  });

  it('Edge: while the checkout is being opened the button is busy and a second press sends nothing', async () => {
    const pending = deferredRoute();
    const script = scriptedBilling({
      plans: [json(FREE_NEVER_SUBSCRIBED)],
      checkout: pending.route,
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    const subscribe = await screen.findByRole('button', { name: message('plans.subscribe') });
    await user.click(subscribe);

    const busy = screen.getByRole('button', { name: message('plans.subscribe') });
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(busy).toBeDisabled();
    await user.click(busy);
    expect(script.posts('/billing/checkout')).toHaveLength(1);

    await act(async () => {
      pending.settle(json({ url: CHECKOUT_URL }));
    });
    expect(redirectTo).toHaveBeenCalledTimes(1);
  });

  it('Edge: a free account that never subscribed is told so and has no manage action', async () => {
    const script = scriptedBilling({ plans: [json(FREE_NEVER_SUBSCRIBED)] });
    renderApp('/plans', { client: script.client });

    expect(await screen.findByText(message('plans.neverSubscribed'))).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: message('plans.manage') })).toBeNull();
  });

  it('Edge: ALREADY_SUBSCRIBED shows the paid Plan and reloads the plan instead of redirecting', async () => {
    const script = scriptedBilling({
      plans: [json(FREE_NEVER_SUBSCRIBED), json(PAID_ACTIVE)],
      checkout: problem('ALREADY_SUBSCRIBED', 'active', 409),
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.subscribe') }));

    expect(await screen.findByText(message('api.error.alreadySubscribed'))).toBeInTheDocument();
    expect(redirectTo).not.toHaveBeenCalled();
    expect(script.planReads()).toBe(2);
    expect(
      await screen.findByRole('button', { name: message('plans.manage') }),
    ).toBeInTheDocument();
  });

  it('Error: BILLING_UNAVAILABLE shows the mapped copy and does not redirect', async () => {
    const script = scriptedBilling({
      plans: [json(FREE_NEVER_SUBSCRIBED)],
      checkout: problem('BILLING_UNAVAILABLE', 'down', 503),
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.subscribe') }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      message('api.error.billingUnavailable'),
    );
    expect(redirectTo).not.toHaveBeenCalled();
    expect(script.posts('/billing/checkout')).toHaveLength(1);
  });
});

describe('plans screen: portal (LGN-215)', () => {
  it('Happy path: an account with a subscription opens the billing page from Manage subscription', async () => {
    const script = scriptedBilling({
      plans: [json(PAID_ACTIVE)],
      portal: json({ url: PORTAL_URL }),
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.manage') }));

    expect(script.posts('/billing/portal')).toHaveLength(1);
    expect(redirectTo).toHaveBeenCalledWith(PORTAL_URL);
    expect(screen.queryByRole('button', { name: message('plans.subscribe') })).toBeNull();
  });

  it('Error: NO_SUBSCRIPTION from the portal shows the mapped copy and does not redirect', async () => {
    const script = scriptedBilling({
      plans: [json(PAID_ACTIVE), json(FREE_NEVER_SUBSCRIBED)],
      portal: problem('NO_SUBSCRIPTION', 'none', 404),
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.manage') }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message('api.error.noSubscription'));
    expect(redirectTo).not.toHaveBeenCalled();
    expect(script.planReads()).toBe(2);
  });
});

describe('plans screen: refund (LGN-215)', () => {
  it('Edge: an account outside the refund window sees no refund action', async () => {
    const script = scriptedBilling({
      plans: [json({ ...PAID_ACTIVE, refund_eligible: false })],
    });
    renderApp('/plans', { client: script.client });

    expect(
      await screen.findByRole('button', { name: message('plans.manage') }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: message('plans.refundAction') })).toBeNull();
  });

  it('Happy path: confirming the refund sends one request and shows the in-progress state from the reload', async () => {
    const script = scriptedBilling({
      plans: [
        json(ELIGIBLE),
        json({ ...ELIGIBLE, refund_eligible: false, refund_state: 'requested' }),
      ],
      refund: ACCEPTED,
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.refundAction') }));
    const dialog = screen.getByRole('dialog', { name: message('plans.refundTitle') });
    await user.click(within(dialog).getByRole('button', { name: message('plans.refundConfirm') }));

    expect(script.posts('/billing/refund')).toHaveLength(1);
    expect(await screen.findByText(message('plans.refundRequested'))).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(screen.queryByRole('button', { name: message('plans.refundAction') })).toBeNull();
  });

  it('Edge: keeping the Plan in the dialog sends nothing', async () => {
    const script = scriptedBilling({ plans: [json(ELIGIBLE)] });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.refundAction') }));
    await user.click(screen.getByRole('button', { name: message('plans.refundKeep') }));

    expect(screen.queryByRole('dialog')).toBeNull();
    expect(script.posts('/billing/refund')).toHaveLength(0);
  });

  it('Edge: Escape closes the refund dialog without sending anything', async () => {
    const script = scriptedBilling({ plans: [json(ELIGIBLE)] });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.refundAction') }));
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).toBeNull();
    expect(script.posts('/billing/refund')).toHaveLength(0);
  });

  it('Error: a refund that is no longer eligible shows the mapped copy inside the dialog', async () => {
    const script = scriptedBilling({
      plans: [json(ELIGIBLE)],
      refund: problem('REFUND_NOT_ELIGIBLE', 'window expired', 409),
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('plans.refundAction') }));
    await user.click(
      within(screen.getByRole('dialog')).getByRole('button', {
        name: message('plans.refundConfirm'),
      }),
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      message('api.error.refundNotEligible'),
    );
    expect(script.posts('/billing/refund')).toHaveLength(1);
  });

  it('Happy path: a completed refund is stated as complete', async () => {
    const script = scriptedBilling({
      plans: [json({ ...FREE_NEVER_SUBSCRIBED, refund_state: 'refunded' })],
    });
    renderApp('/plans', { client: script.client });

    expect(await screen.findByText(message('plans.refundCompleted'))).toBeInTheDocument();
  });

  it('Error: a failed refund says the right is back and offers the refund again while eligible', async () => {
    const script = scriptedBilling({
      plans: [json({ ...ELIGIBLE, refund_state: 'failed' })],
    });
    renderApp('/plans', { client: script.client });

    expect(await screen.findByText(message('plans.refundFailed'))).toBeInTheDocument();
    expect(screen.getByRole('button', { name: message('plans.refundAction') })).toBeInTheDocument();
  });
});

describe('plans screen states (LGN-215)', () => {
  it('Edge: while the plan loads the screen shows the loading line and no actions', () => {
    const script = scriptedBilling({ plans: [new Promise(() => undefined)] });
    renderApp('/plans', { client: script.client });

    expect(screen.getByText(message('plans.loading'))).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: message('plans.subscribe') })).toBeNull();
  });

  it('Error: a failed plan read shows the shared error state and retries with one more read', async () => {
    const script = scriptedBilling({
      plans: [problem('INTERNAL_ERROR', 'boom', 500), json(FREE_NEVER_SUBSCRIBED)],
    });
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });

    expect(await screen.findByRole('alert')).toHaveTextContent(message('plan.loadFailed'));
    await user.click(screen.getByRole('button', { name: message('common.retry') }));

    expect(
      await screen.findByRole('button', { name: message('plans.subscribe') }),
    ).toBeInTheDocument();
    expect(script.planReads()).toBe(2);
  });
});

describe('plans screen layout and standing conditions (DESIGN.md)', () => {
  it('Happy path: the page title is the shared page header', async () => {
    const script = scriptedBilling({ plans: [json(FREE_NEVER_SUBSCRIBED)] });
    renderApp('/plans', { client: script.client });

    expect(
      await screen.findByRole('heading', { level: 1, name: message('plans.title') }),
    ).toBeInTheDocument();
  });

  it('Happy path: an ending subscription is a warning notice and the period end an info notice', async () => {
    const script = scriptedBilling({
      plans: [json({ ...PAID_ACTIVE, cancel_at_period_end: true })],
    });
    renderApp('/plans', { client: script.client });

    const cancellation = (await screen.findByText(message('plans.cancelAtPeriodEnd'))).closest(
      '.lg-notice',
    );
    expect(cancellation).toHaveClass('lg-notice--warning');
    expect(cancellation).toHaveAttribute('role', 'status');

    const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' }).format(
      new Date(PAID_ACTIVE.current_period_end),
    );
    const period = screen.getByText(messageWith('plans.periodEnd', { date })).closest('.lg-notice');
    expect(period).toHaveClass('lg-notice--info');
    expect(period).toHaveAttribute('role', 'status');
  });

  it('Edge: an account that never subscribed gets one muted line, not a notice', async () => {
    const script = scriptedBilling({ plans: [json(FREE_NEVER_SUBSCRIBED)] });
    renderApp('/plans', { client: script.client });

    const line = await screen.findByText(message('plans.neverSubscribed'));
    expect(line).toHaveClass('lg-plans__text');
    expect(line.closest('.lg-notice')).toBeNull();
  });
});

describe('plans screen: paid advantages (LGN-340)', () => {
  async function paidCard(): Promise<HTMLElement> {
    const heading = await screen.findByRole('heading', { name: message('account.planPaid') });
    const card = heading.closest('article');
    expect(card).not.toBeNull();
    return card as HTMLElement;
  }

  it('Happy path: a free account sees No ads as a Paid plan advantage', async () => {
    const script = scriptedBilling({ plans: [json(FREE_NEVER_SUBSCRIBED)] });
    renderApp('/plans', { client: script.client });

    const paid = await paidCard();
    const advantages = within(paid).getByRole('list', { name: message('plans.paidAdvantages') });
    expect(within(advantages).getByText(message('plans.paidNoAds'))).toBeInTheDocument();
  });

  it('Edge: the Free plan card does not list the Paid advantages', async () => {
    const script = scriptedBilling({ plans: [json(FREE_NEVER_SUBSCRIBED)] });
    renderApp('/plans', { client: script.client });

    const heading = await screen.findByRole('heading', { name: message('account.planFree') });
    const free = heading.closest('article');
    expect(free).not.toBeNull();
    expect(within(free as HTMLElement).queryByText(message('plans.paidNoAds'))).toBeNull();
  });

  it('Edge: a paid account still sees No ads in its current plan card', async () => {
    const script = scriptedBilling({ plans: [json(PAID_ACTIVE)] });
    renderApp('/plans', { client: script.client });

    const paid = await paidCard();
    expect(
      within(paid).getByText(messageWith('plans.current', { plan: message('account.planPaid') })),
    ).toBeInTheDocument();
    expect(within(paid).getByText(message('plans.paidNoAds'))).toBeInTheDocument();
  });
});

describe('plans screen: return from checkout (LGN-256)', () => {
  beforeEach(() => {
    vi.useFakeTimers({
      toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date'],
    });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  async function advance(ms: number) {
    await act(async () => {
      await vi.advanceTimersByTimeAsync(ms);
    });
  }

  const ACTIVATED_COPY = messageWith('plans.checkoutActivated', {
    plan: message('account.planPaid'),
  });

  function expectCheckoutParamRemoved() {
    expect(navigateSpy).toHaveBeenCalledWith({ pathname: '/plans', search: '' }, { replace: true });
  }

  it('Happy path: a Free plan that turns paid on a later poll shows the notice and drops the param', async () => {
    const script = scriptedBilling({
      plans: [json(FREE_NEVER_SUBSCRIBED), json(FREE_NEVER_SUBSCRIBED), json(PAID_ACTIVE)],
    });
    renderApp('/plans?checkout=success', { client: script.client });

    await advance(0);
    expect(screen.getByText(message('plans.checkoutConfirming'))).toBeInTheDocument();
    expect(screen.queryByText(ACTIVATED_COPY)).toBeNull();

    await advance(2000);
    expect(screen.getByText(message('plans.checkoutConfirming'))).toBeInTheDocument();

    await advance(2000);
    await advance(1);
    expect(screen.getByText(ACTIVATED_COPY)).toBeInTheDocument();
    expect(screen.queryByText(message('plans.checkoutConfirming'))).toBeNull();
    expect(script.planReads()).toBe(3);
    expectCheckoutParamRemoved();
  });

  it('Edge: a delayed webhook keeps confirming and never presents Free as the final state', async () => {
    const script = scriptedBilling({ plans: [json(FREE_NEVER_SUBSCRIBED)] });
    renderApp('/plans?checkout=success', { client: script.client });

    await advance(0);
    await advance(4000);

    expect(screen.getByText(message('plans.checkoutConfirming'))).toBeInTheDocument();
    expect(
      screen.queryByText(messageWith('plans.current', { plan: message('account.planFree') })),
    ).toBeNull();
    expect(screen.queryByRole('button', { name: message('plans.subscribe') })).toBeNull();
    expect(screen.queryByText(ACTIVATED_COPY)).toBeNull();
    expect(navigateSpy).not.toHaveBeenCalled();
  });

  it('Edge: the wait limit shows the processing message and Check again reads the plan once more', async () => {
    const plans: Route[] = [json(FREE_NEVER_SUBSCRIBED)];
    const script = scriptedBilling({ plans });
    renderApp('/plans?checkout=success', { client: script.client });

    await advance(0);
    await advance(CHECKOUT_CONFIRM_LIMIT_MS);

    expect(screen.getByText(message('plans.checkoutProcessing'))).toBeInTheDocument();
    expect(screen.queryByText(message('plans.checkoutConfirming'))).toBeNull();
    expectCheckoutParamRemoved();

    const readsBefore = script.planReads();
    plans.push(json(PAID_ACTIVE));
    fireEvent.click(screen.getByRole('button', { name: message('plans.checkoutCheckAgain') }));
    await advance(0);

    expect(script.planReads()).toBe(readsBefore + 1);
    expect(screen.getByText(ACTIVATED_COPY)).toBeInTheDocument();
    expect(screen.queryByText(message('plans.checkoutProcessing'))).toBeNull();
  });

  it('Edge: checkout=canceled keeps the previous plan, shows no message and drops the param', async () => {
    const script = scriptedBilling({ plans: [json(PAID_ACTIVE)] });
    renderApp('/plans?checkout=canceled', { client: script.client });

    await advance(0);

    expect(
      screen.getByText(messageWith('plans.current', { plan: message('account.planPaid') })),
    ).toBeInTheDocument();
    expect(screen.queryByText(message('plans.checkoutConfirming'))).toBeNull();
    expect(screen.queryByText(message('plans.checkoutProcessing'))).toBeNull();
    expect(screen.queryByText(ACTIVATED_COPY)).toBeNull();
    expectCheckoutParamRemoved();
  });

  it('Happy path: an account already paid on the first read shows the notice directly', async () => {
    const script = scriptedBilling({ plans: [json(PAID_ACTIVE)] });
    renderApp('/plans?checkout=success', { client: script.client });

    await advance(0);

    expect(screen.getByText(ACTIVATED_COPY)).toBeInTheDocument();
    expect(screen.queryByText(message('plans.checkoutConfirming'))).toBeNull();
    expect(script.planReads()).toBe(1);
    expectCheckoutParamRemoved();
    expect(redirectTo).not.toHaveBeenCalled();
  });
});

describe('plans screen: step-up for a sensitive action (LGN-446)', () => {
  const CHALLENGE = {
    challenge_id: 'challenge-1',
    expires_in: 600,
    resend_after: 60,
    email_masked: 'a***@b.test',
  };
  const GRANT = { step_up_token: 'grant-1', expires_in: 600 };

  function stepUpLimited(retryAfter: string) {
    return {
      status: 429,
      body: JSON.stringify({ error: { code: 'RATE_LIMITED', message: 'slow down' } }),
      retryAfter,
    };
  }

  async function openStepUp(script: ReturnType<typeof scriptedBilling>) {
    const user = userEvent.setup();
    renderApp('/plans', { client: script.client });
    await user.click(await screen.findByRole('button', { name: message('plans.refundAction') }));
    await user.click(
      within(screen.getByRole('dialog')).getByRole('button', {
        name: message('plans.refundConfirm'),
      }),
    );
    return user;
  }

  it('Happy path: a refused refund opens the code step and retries with the granted token', async () => {
    const script = scriptedBilling({
      plans: [
        json(ELIGIBLE),
        json({ ...ELIGIBLE, refund_eligible: false, refund_state: 'requested' }),
      ],
      refund: [problem('STEP_UP_REQUIRED', 'confirm', 403), ACCEPTED],
      stepUp: json(CHALLENGE, 202),
      stepUpVerify: json(GRANT),
    });

    const user = await openStepUp(script);

    expect(
      await screen.findByText(
        messageWith('stepUp.instruction', { email: 'a***@b.test', minutes: 10 }),
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole('dialog', { name: message('stepUp.title') })).toBeInTheDocument();

    const field = screen.getByLabelText(message('stepUp.codeLabel'));
    expect(field).toHaveFocus();
    await user.type(field, '123456');
    await user.click(screen.getByRole('button', { name: message('stepUp.submit') }));

    expect(script.posts('/auth/step-up/verify')[0]?.body).toBe(
      JSON.stringify({ challenge_id: 'challenge-1', code: '123456' }),
    );
    const refunds = script.posts('/billing/refund');
    expect(refunds).toHaveLength(2);
    expect(refunds[1]?.headers).toMatchObject({ 'X-Step-Up-Token': 'grant-1' });

    expect(await screen.findByText(message('plans.refundRequested'))).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('Error: a wrong code keeps the dialog open and sends no second refund', async () => {
    const script = scriptedBilling({
      plans: [json(ELIGIBLE)],
      refund: problem('STEP_UP_REQUIRED', 'confirm', 403),
      stepUp: json(CHALLENGE, 202),
      stepUpVerify: problem('OTP_INVALID', 'wrong', 401),
    });

    const user = await openStepUp(script);
    await screen.findByLabelText(message('stepUp.codeLabel'));
    await user.type(screen.getByLabelText(message('stepUp.codeLabel')), '000000');
    await user.click(screen.getByRole('button', { name: message('stepUp.submit') }));

    expect(await screen.findByText(message('stepUp.codeInvalid'))).toBeInTheDocument();
    expect(screen.getByLabelText(message('stepUp.codeLabel'))).toHaveAttribute(
      'aria-invalid',
      'true',
    );
    expect(script.posts('/billing/refund')).toHaveLength(1);
    expect(screen.getByRole('dialog', { name: message('stepUp.title') })).toBeInTheDocument();
  });

  it('Edge: the resend waits out its cooldown, then sends a new code the submit uses', async () => {
    const script = scriptedBilling({
      plans: [json(ELIGIBLE)],
      refund: [problem('STEP_UP_REQUIRED', 'confirm', 403), ACCEPTED],
      stepUp: [
        json({ ...CHALLENGE, resend_after: 1 }, 202),
        json({ ...CHALLENGE, challenge_id: 'challenge-2' }, 202),
      ],
      stepUpVerify: json(GRANT),
    });

    const user = await openStepUp(script);
    await screen.findByLabelText(message('stepUp.codeLabel'));

    const resend = screen.getByTestId('step-up-resend');
    expect(resend).toHaveAttribute('aria-disabled', 'true');
    expect(screen.getByText(/You can ask again in \d+s/)).toBeInTheDocument();

    await user.click(resend);
    expect(script.posts('/auth/step-up')).toHaveLength(1);

    await vi.waitFor(() => expect(resend).toHaveAttribute('aria-disabled', 'false'), {
      timeout: 4000,
    });
    await user.click(resend);
    await vi.waitFor(() => expect(script.posts('/auth/step-up')).toHaveLength(2));

    await user.type(screen.getByLabelText(message('stepUp.codeLabel')), '123456');
    await user.click(screen.getByRole('button', { name: message('stepUp.submit') }));

    await vi.waitFor(() =>
      expect(script.posts('/auth/step-up/verify')[0]?.body).toBe(
        JSON.stringify({ challenge_id: 'challenge-2', code: '123456' }),
      ),
    );
    await vi.waitFor(() =>
      expect(script.posts('/billing/refund')[1]?.headers).toMatchObject({
        'X-Step-Up-Token': 'grant-1',
      }),
    );
  });

  it('Error: the first code request rate-limited keeps Retry blocked until the wait ends', async () => {
    const script = scriptedBilling({
      plans: [json(ELIGIBLE)],
      refund: problem('STEP_UP_REQUIRED', 'confirm', 403),
      stepUp: [stepUpLimited('1'), json(CHALLENGE, 202)],
      stepUpVerify: json(GRANT),
    });

    const user = await openStepUp(script);

    const retry = await screen.findByRole('button', { name: message('common.retry') });
    expect(retry).toBeDisabled();
    expect(screen.getByTestId('step-up-send-failure')).toHaveTextContent(
      messageWith('stepUp.rateLimited', { seconds: 1 }),
    );

    await vi.waitFor(() => expect(retry).toBeEnabled(), { timeout: 3000 });
    await user.click(retry);
    expect(await screen.findByLabelText(message('stepUp.codeLabel'))).toBeInTheDocument();
  });

  it('Error: a rate-limited resend says so in the form and leaves the Confirm free', async () => {
    const script = scriptedBilling({
      plans: [
        json(ELIGIBLE),
        json({ ...ELIGIBLE, refund_eligible: false, refund_state: 'requested' }),
      ],
      refund: [problem('STEP_UP_REQUIRED', 'confirm', 403), ACCEPTED],
      stepUp: [json({ ...CHALLENGE, resend_after: 0 }, 202), stepUpLimited('60')],
      stepUpVerify: json(GRANT),
    });

    const user = await openStepUp(script);
    await screen.findByLabelText(message('stepUp.codeLabel'));
    await user.click(screen.getByTestId('step-up-resend'));

    expect(await screen.findByTestId('step-up-resend-failure')).toHaveTextContent(
      messageWith('stepUp.rateLimited', { seconds: 60 }),
    );
    const confirm = screen.getByRole('button', { name: message('stepUp.submit') });
    expect(confirm).toBeEnabled();

    await user.type(screen.getByLabelText(message('stepUp.codeLabel')), '123456');
    await user.click(confirm);

    await vi.waitFor(() => expect(script.posts('/billing/refund')).toHaveLength(2));
    expect(script.posts('/billing/refund')[1]?.headers).toMatchObject({
      'X-Step-Up-Token': 'grant-1',
    });
  });

  it('Error: a grant refused for another action says so and starts a fresh challenge', async () => {
    const script = scriptedBilling({
      plans: [
        json(ELIGIBLE),
        json({ ...ELIGIBLE, refund_eligible: false, refund_state: 'requested' }),
      ],
      refund: [
        problem('STEP_UP_REQUIRED', 'confirm', 403),
        problem('STEP_UP_INVALID', 'another action', 403),
        ACCEPTED,
      ],
      stepUp: [json(CHALLENGE, 202), json({ ...CHALLENGE, challenge_id: 'challenge-2' }, 202)],
      stepUpVerify: json(GRANT),
    });

    const user = await openStepUp(script);
    await screen.findByLabelText(message('stepUp.codeLabel'));
    await user.type(screen.getByLabelText(message('stepUp.codeLabel')), '123456');
    await user.click(screen.getByRole('button', { name: message('stepUp.submit') }));

    expect(await screen.findByText(failureMessage('stepUpInvalid'))).toBeInTheDocument();
    expect(screen.queryByText(message('stepUp.grantExpired'))).toBeNull();
    await vi.waitFor(() => expect(script.posts('/auth/step-up')).toHaveLength(2));

    await user.type(screen.getByLabelText(message('stepUp.codeLabel')), '654321');
    await user.click(screen.getByRole('button', { name: message('stepUp.submit') }));

    await vi.waitFor(() => expect(script.posts('/billing/refund')).toHaveLength(3));
    expect(await screen.findByText(message('plans.refundRequested'))).toBeInTheDocument();
  });

  it('Error: a rate-limited code check blocks Confirm until the wait ends', async () => {
    const script = scriptedBilling({
      plans: [json(ELIGIBLE)],
      refund: problem('STEP_UP_REQUIRED', 'confirm', 403),
      stepUp: json(CHALLENGE, 202),
      stepUpVerify: [stepUpLimited('1'), json(GRANT)],
    });

    const user = await openStepUp(script);
    await screen.findByLabelText(message('stepUp.codeLabel'));
    await user.type(screen.getByLabelText(message('stepUp.codeLabel')), '123456');
    await user.click(screen.getByRole('button', { name: message('stepUp.submit') }));

    const confirm = screen.getByRole('button', { name: message('stepUp.submit') });
    await vi.waitFor(() => expect(confirm).toBeDisabled());
    await vi.waitFor(() => expect(confirm).toBeEnabled(), { timeout: 3000 });
  });

  it('Edge: Escape closes the code step without running the action', async () => {
    const script = scriptedBilling({
      plans: [json(ELIGIBLE)],
      refund: problem('STEP_UP_REQUIRED', 'confirm', 403),
      stepUp: json(CHALLENGE, 202),
      stepUpVerify: json(GRANT),
    });

    const user = await openStepUp(script);
    await screen.findByLabelText(message('stepUp.codeLabel'));
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).toBeNull();
    expect(script.posts('/billing/refund')).toHaveLength(1);
  });

  it('Edge: a refund refused by the provider after the grant shows that copy, not the code step', async () => {
    const script = scriptedBilling({
      plans: [json(ELIGIBLE)],
      refund: [
        problem('STEP_UP_REQUIRED', 'confirm', 403),
        problem('REFUND_NOT_ELIGIBLE', 'window expired', 409),
      ],
      stepUp: json(CHALLENGE, 202),
      stepUpVerify: json(GRANT),
    });

    const user = await openStepUp(script);
    await screen.findByLabelText(message('stepUp.codeLabel'));
    await user.type(screen.getByLabelText(message('stepUp.codeLabel')), '123456');
    await user.click(screen.getByRole('button', { name: message('stepUp.submit') }));

    expect(await screen.findByText(message('api.error.refundNotEligible'))).toBeInTheDocument();
    expect(screen.getByRole('dialog', { name: message('plans.refundTitle') })).toBeInTheDocument();
    expect(script.posts('/billing/refund')).toHaveLength(2);
  });

  it('Edge: with the step-up requirement off the refund runs straight through', async () => {
    const script = scriptedBilling({
      plans: [
        json(ELIGIBLE),
        json({ ...ELIGIBLE, refund_eligible: false, refund_state: 'requested' }),
      ],
      refund: ACCEPTED,
    });

    await openStepUp(script);

    expect(await screen.findByText(message('plans.refundRequested'))).toBeInTheDocument();
    expect(script.posts('/auth/step-up')).toHaveLength(0);
    expect(script.posts('/billing/refund')).toHaveLength(1);
  });
});
