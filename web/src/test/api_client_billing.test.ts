import { describe, expect, it } from 'vitest';
import { createApiClient } from '../api/client';
import { DefensiveParseFailure, DomainFailure } from '../api/errors';
import { createFakeTransport, errorOutcome, successOutcome } from './fake_transport';

const baseUrl = 'http://api.test';

function clientWith(fake: ReturnType<typeof createFakeTransport>) {
  return createApiClient({ baseUrl, transport: fake.transport });
}

const CHECKOUT_URL = 'https://checkout.stripe.com/c/pay/abc';
const PORTAL_URL = 'https://billing.stripe.com/p/session/xyz';

describe('billing checkout client (LGN-215, LGN-210 contract)', () => {
  it('Happy path: createCheckout posts once with no body and returns the provider URL', async () => {
    const fake = createFakeTransport(
      successOutcome({ url: CHECKOUT_URL, expires_at: '2026-11-17T10:00:00Z' }),
    );

    await expect(clientWith(fake).createCheckout()).resolves.toBe(CHECKOUT_URL);

    expect(fake.lastRequest).toMatchObject({
      method: 'POST',
      url: `${baseUrl}/v1/billing/checkout`,
      credentials: 'omit',
    });
    expect(fake.lastRequest?.body).toBeUndefined();
    expect(fake.attempts).toBe(1);
  });

  it('Error: ALREADY_SUBSCRIBED keeps its code and takes the already-subscribed kind', async () => {
    const fake = createFakeTransport(errorOutcome('ALREADY_SUBSCRIBED', 'active', 409));

    const error = await clientWith(fake)
      .createCheckout()
      .catch((cause: unknown) => cause);

    expect(error).toBeInstanceOf(DomainFailure);
    expect(error).toMatchObject({
      kind: 'alreadySubscribed',
      status: 409,
      code: 'ALREADY_SUBSCRIBED',
    });
    expect(fake.attempts).toBe(1);
  });

  it('Error: BILLING_UNAVAILABLE takes the billing-unavailable kind and is not repeated', async () => {
    const fake = createFakeTransport(errorOutcome('BILLING_UNAVAILABLE', 'down', 503));

    await expect(clientWith(fake).createCheckout()).rejects.toMatchObject({
      kind: 'billingUnavailable',
      status: 503,
    });
    expect(fake.attempts).toBe(1);
  });

  it('Edge: a 200 answer without a provider URL is an unreadable answer', async () => {
    const fake = createFakeTransport(successOutcome({ expires_at: '2026-11-17T10:00:00Z' }));

    await expect(clientWith(fake).createCheckout()).rejects.toBeInstanceOf(DefensiveParseFailure);
  });

  it('Edge: a 200 answer with a non-HTTPS URL is refused, not navigated to', async () => {
    const fake = createFakeTransport(successOutcome({ url: ['javas', 'cript:alert(1)'].join('') }));

    await expect(clientWith(fake).createCheckout()).rejects.toBeInstanceOf(DefensiveParseFailure);
  });

  it('Error: a transport failure is offline and the POST is never repeated', async () => {
    const fake = createFakeTransport({ failure: new TypeError('network down') });

    await expect(clientWith(fake).createCheckout()).rejects.toMatchObject({ kind: 'offline' });
    expect(fake.attempts).toBe(1);
  });
});

describe('billing portal client (LGN-215, LGN-212 contract)', () => {
  it('Happy path: openPortal posts to the portal and returns its URL', async () => {
    const fake = createFakeTransport(successOutcome({ url: PORTAL_URL }));

    await expect(clientWith(fake).openPortal()).resolves.toBe(PORTAL_URL);

    expect(fake.lastRequest).toMatchObject({ method: 'POST', url: `${baseUrl}/v1/billing/portal` });
    expect(fake.attempts).toBe(1);
  });

  it('Error: NO_SUBSCRIPTION takes the no-subscription kind', async () => {
    const fake = createFakeTransport(errorOutcome('NO_SUBSCRIPTION', 'none', 404));

    await expect(clientWith(fake).openPortal()).rejects.toMatchObject({
      kind: 'noSubscription',
      status: 404,
      code: 'NO_SUBSCRIPTION',
    });
  });

  it('Edge: an answer without a URL is an unreadable answer', async () => {
    const fake = createFakeTransport(successOutcome({}));

    await expect(clientWith(fake).openPortal()).rejects.toBeInstanceOf(DefensiveParseFailure);
  });
});

describe('billing refund client (LGN-215, LGN-213 contract)', () => {
  it('Happy path: requestRefund posts once and resolves on the 202 answer', async () => {
    const fake = createFakeTransport({ status: 202, body: '' });

    await expect(clientWith(fake).requestRefund()).resolves.toBeUndefined();

    expect(fake.lastRequest).toMatchObject({ method: 'POST', url: `${baseUrl}/v1/billing/refund` });
    expect(fake.attempts).toBe(1);
  });

  it('Error: REFUND_NOT_ELIGIBLE takes the not-eligible kind and is not repeated', async () => {
    const fake = createFakeTransport(errorOutcome('REFUND_NOT_ELIGIBLE', 'window expired', 409));

    await expect(clientWith(fake).requestRefund()).rejects.toMatchObject({
      kind: 'refundNotEligible',
      status: 409,
      code: 'REFUND_NOT_ELIGIBLE',
    });
    expect(fake.attempts).toBe(1);
  });

  it('Error: a transport failure is offline and the refund is never sent twice', async () => {
    const fake = createFakeTransport({ failure: new TypeError('network down') });

    await expect(clientWith(fake).requestRefund()).rejects.toMatchObject({ kind: 'offline' });
    expect(fake.attempts).toBe(1);
  });
});

describe('billing step-up client (LGN-446 contract)', () => {
  it('Happy path: requestStepUp posts the action and decodes the challenge', async () => {
    const fake = createFakeTransport(
      successOutcome(
        {
          challenge_id: 'challenge-1',
          expires_in: 600,
          resend_after: 60,
          email_masked: 'a***@b.test',
        },
        202,
      ),
    );

    await expect(clientWith(fake).requestStepUp('billing_refund')).resolves.toEqual({
      challengeId: 'challenge-1',
      expiresIn: 600,
      resendAfter: 60,
      emailMasked: 'a***@b.test',
    });

    expect(fake.lastRequest).toMatchObject({
      method: 'POST',
      url: `${baseUrl}/v1/auth/step-up`,
      body: JSON.stringify({ action: 'billing_refund' }),
    });
  });

  it('Happy path: verifyStepUp sends the challenge and code and decodes the grant', async () => {
    const fake = createFakeTransport(successOutcome({ step_up_token: 'grant-1', expires_in: 600 }));

    await expect(
      clientWith(fake).verifyStepUp({ challengeId: 'challenge-1', code: '123456' }),
    ).resolves.toEqual({ token: 'grant-1', expiresIn: 600 });

    expect(fake.lastRequest).toMatchObject({
      method: 'POST',
      url: `${baseUrl}/v1/auth/step-up/verify`,
      body: JSON.stringify({ challenge_id: 'challenge-1', code: '123456' }),
    });
  });

  it('Edge: a challenge without the masked email is an unreadable answer', async () => {
    const fake = createFakeTransport(
      successOutcome({ challenge_id: 'challenge-1', expires_in: 600, resend_after: 60 }, 202),
    );

    await expect(clientWith(fake).requestStepUp('billing_cancel')).rejects.toBeInstanceOf(
      DefensiveParseFailure,
    );
  });

  it('Error: STEP_UP_REQUIRED takes the step-up kind and is not repeated', async () => {
    const fake = createFakeTransport(errorOutcome('STEP_UP_REQUIRED', 'confirm', 403));

    await expect(clientWith(fake).requestRefund()).rejects.toMatchObject({
      kind: 'stepUpRequired',
      status: 403,
      code: 'STEP_UP_REQUIRED',
    });
    expect(fake.attempts).toBe(1);
  });

  it('Error: STEP_UP_INVALID takes its own kind', async () => {
    const fake = createFakeTransport(errorOutcome('STEP_UP_INVALID', 'other action', 403));

    await expect(clientWith(fake).requestRefund('grant-1')).rejects.toMatchObject({
      kind: 'stepUpInvalid',
      code: 'STEP_UP_INVALID',
    });
  });

  it('Happy path: a granted refund carries the token in the step-up header', async () => {
    const fake = createFakeTransport({ status: 202, body: '' });

    await expect(clientWith(fake).requestRefund('grant-1')).resolves.toBeUndefined();

    expect(fake.lastRequest?.headers).toMatchObject({ 'X-Step-Up-Token': 'grant-1' });
  });

  it('Edge: a refund without a grant carries no step-up header', async () => {
    const fake = createFakeTransport({ status: 202, body: '' });

    await clientWith(fake).requestRefund();

    expect(fake.lastRequest?.headers).not.toHaveProperty('X-Step-Up-Token');
  });
});
