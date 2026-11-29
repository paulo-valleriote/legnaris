import { describe, expect, it } from 'vitest';
import { DefensiveParseFailure } from '../api/errors';
import { parseStepUpChallenge, parseStepUpGrant } from '../api/models/step_up';

const CHALLENGE = {
  challenge_id: 'challenge-1',
  expires_in: 600,
  resend_after: 60,
  email_masked: 'a***@b.test',
};

describe('step-up challenge model (LGN-446 contract)', () => {
  it('Happy path: a full challenge answer decodes to the client shape', () => {
    expect(parseStepUpChallenge(CHALLENGE)).toEqual({
      challengeId: 'challenge-1',
      expiresIn: 600,
      resendAfter: 60,
      emailMasked: 'a***@b.test',
    });
  });

  it('Edge: a missing masked email is an unreadable answer, never shown as an empty address', () => {
    const withoutEmail: Record<string, unknown> = { ...CHALLENGE };
    delete withoutEmail['email_masked'];

    expect(() => parseStepUpChallenge(withoutEmail)).toThrow(DefensiveParseFailure);
  });

  it('Edge: a string expiry is refused instead of coerced', () => {
    expect(() => parseStepUpChallenge({ ...CHALLENGE, expires_in: '600' })).toThrow(
      DefensiveParseFailure,
    );
  });

  it('Edge: a non-object answer is an unreadable answer', () => {
    expect(() => parseStepUpChallenge(null)).toThrow(DefensiveParseFailure);
    expect(() => parseStepUpChallenge([])).toThrow(DefensiveParseFailure);
  });
});

describe('step-up grant model (LGN-446 contract)', () => {
  it('Happy path: the grant answer decodes the token and its lifetime', () => {
    expect(parseStepUpGrant({ step_up_token: 'grant-1', expires_in: 600 })).toEqual({
      token: 'grant-1',
      expiresIn: 600,
    });
  });

  it('Edge: an empty token is refused, never sent as an empty header', () => {
    expect(() => parseStepUpGrant({ step_up_token: '', expires_in: 600 })).toThrow(
      DefensiveParseFailure,
    );
  });

  it('Edge: a missing token is an unreadable answer', () => {
    expect(() => parseStepUpGrant({ expires_in: 600 })).toThrow(DefensiveParseFailure);
  });
});
