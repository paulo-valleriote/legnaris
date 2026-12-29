import { describe, expect, it } from 'vitest';
import {
  apperrKind,
  classifyDomainFailure,
  failureCopy,
  failureKind,
  failureMessage,
  offlineFailure,
  parseFailureMessage,
} from '../api/error_mapper';
import { DomainFailure } from '../api/errors';
import type { FailureKind } from '../api/errors';
import { messages } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';

const dedicated: ReadonlyArray<readonly [string, FailureKind]> = [
  ['INVALID_JSON', 'clientFault'],
  ['INVALID_REQUEST', 'invalidEdit'],
  ['UNKNOWN_FIELD', 'renderMismatch'],
  ['METHOD_NOT_ALLOWED', 'clientFault'],
  ['NOT_FOUND', 'notFound'],
  ['INTERNAL_ERROR', 'serverError'],
  ['UNAUTHORIZED', 'unauthorized'],
  ['FORBIDDEN', 'forbidden'],
  ['RATE_LIMITED', 'rateLimited'],
  ['CONNECTION_LIMIT', 'connectionLimit'],
  ['OTP_INVALID', 'invalidCode'],
  ['EMAIL_UNAVAILABLE', 'emailUnavailable'],
  ['NOT_READY', 'serverError'],
  ['CONFLICT', 'conflict'],
  ['DISPOSABLE_EMAIL', 'disposableEmail'],
  ['CYCLE_DETECTED', 'invalidEdit'],
  ['INVALID_DEPENDENCY', 'invalidEdit'],
  ['INVALID_PATH', 'invalidEdit'],
  ['VALIDATION', 'invalidEdit'],
  ['INVALID_SIGNATURE', 'clientFault'],
  ['SHEET_LIMIT_REACHED', 'sheetLimitReached'],
  ['ALREADY_SUBSCRIBED', 'alreadySubscribed'],
  ['BILLING_UNAVAILABLE', 'billingUnavailable'],
  ['NO_SUBSCRIPTION', 'noSubscription'],
  ['REFUND_NOT_ELIGIBLE', 'refundNotEligible'],
  ['STEP_UP_REQUIRED', 'stepUpRequired'],
  ['STEP_UP_INVALID', 'stepUpInvalid'],
  ['SHEET_IMPORT_SCHEMA_UNSUPPORTED', 'sheetImportSchemaUnsupported'],
  ['PASSWORD_TOO_LONG', 'passwordTooLong'],
  ['PAYLOAD_TOO_LARGE', 'clientFault'],
  ['UNSUPPORTED_MEDIA_TYPE', 'clientFault'],
  ['CAMPAIGN_NOT_FOUND', 'campaignNotFound'],
  ['CAMPAIGN_FULL', 'campaignFull'],
  ['CAMPAIGN_FORBIDDEN', 'campaignForbidden'],
  ['INVALID_INVITE', 'invalidInvite'],
  ['TEMPLATE_MISMATCH', 'templateMismatch'],
  ['SHEET_ALREADY_LINKED', 'sheetAlreadyLinked'],
  ['SHEET_KIND_MISMATCH', 'sheetKindMismatch'],
  ['PLAN_LIMIT_REACHED', 'planLimitReached'],
  ['PASSWORD_REQUIRED', 'passwordRequired'],
  ['SHEET_NAME_INVALID', 'invalidSheetName'],
  ['SHEET_NAME_TOO_LONG', 'sheetNameTooLong'],
];

const keyByKind: Record<FailureKind, MessageKey> = {
  clientFault: 'api.error.clientFault',
  invalidEdit: 'api.error.invalidEdit',
  renderMismatch: 'api.error.renderMismatch',
  notFound: 'api.error.notFound',
  serverError: 'api.error.serverError',
  offline: 'api.error.offline',
  unauthorized: 'api.error.unauthorized',
  forbidden: 'api.error.forbidden',
  rateLimited: 'api.error.rateLimited',
  connectionLimit: 'api.error.connectionLimit',
  unknown: 'api.error.unknown',
  invalidCode: 'api.error.invalidCode',
  emailUnavailable: 'api.error.emailUnavailable',
  conflict: 'api.error.conflict',
  disposableEmail: 'api.error.disposableEmail',
  sheetLimitReached: 'api.error.sheetLimitReached',
  generationInProgress: 'api.error.generationInProgress',
  planUpgradeRequired: 'api.error.planUpgradeRequired',
  quotaExceeded: 'api.error.quotaExceeded',
  llmConsentRequired: 'api.error.llmConsentRequired',
  providerUnavailable: 'api.error.providerUnavailable',
  generationCapReached: 'api.error.generationCapReached',
  generationFailed: 'api.error.generationFailed',
  generationTimeout: 'api.error.generationTimeout',
  alreadySubscribed: 'api.error.alreadySubscribed',
  billingUnavailable: 'api.error.billingUnavailable',
  noSubscription: 'api.error.noSubscription',
  refundNotEligible: 'api.error.refundNotEligible',
  stepUpRequired: 'api.error.stepUpRequired',
  stepUpInvalid: 'api.error.stepUpInvalid',
  sheetImportSchemaUnsupported: 'api.error.sheetImportSchemaUnsupported',
  passwordTooLong: 'api.error.passwordTooLong',
  campaignNotFound: 'api.error.campaignNotFound',
  campaignFull: 'api.error.campaignFull',
  campaignForbidden: 'api.error.campaignForbidden',
  invalidInvite: 'api.error.invalidInvite',
  templateMismatch: 'api.error.templateMismatch',
  sheetAlreadyLinked: 'api.error.sheetAlreadyLinked',
  sheetKindMismatch: 'api.error.sheetKindMismatch',
  planLimitReached: 'api.error.planLimitReached',
  passwordRequired: 'api.error.passwordRequired',
  invalidSheetName: 'sheet.nameRequired',
  sheetNameTooLong: 'sheet.nameTooLong',
};

describe('backend code to failure kind', () => {
  it('Edge: a code the backend does not define takes the generic kind', () => {
    expect(apperrKind('SOMETHING_NEW')).toBe('unknown');
  });

  it('Edge: an empty code cannot masquerade as a mapped one', () => {
    expect(apperrKind('')).toBe('unknown');
  });

  it('Happy path: each code with a dedicated kind maps to it', () => {
    for (const [code, kind] of dedicated) {
      expect(apperrKind(code)).toBe(kind);
    }
  });
});

describe('classifying a domain failure', () => {
  it('Edge: an unmapped code keeps its raw code and the server message with the generic kind', () => {
    const classified = classifyDomainFailure(
      new DomainFailure({
        kind: 'unknown',
        status: 409,
        code: 'SOMETHING_NEW',
        message: 'already exists',
      }),
    );

    expect(classified.kind).toBe('unknown');
    expect(classified.code).toBe('SOMETHING_NEW');
    expect(classified.message).toBe('already exists');
  });

  it('Edge: a failure with no code is classified as generic without inventing one', () => {
    const classified = classifyDomainFailure(new DomainFailure({ kind: 'unknown', status: 500 }));

    expect(classified.kind).toBe('unknown');
    expect(classified.code).toBeUndefined();
  });

  it('Happy path: a failure with a dedicated code gets that kind, keeping status, code and message', () => {
    const classified = classifyDomainFailure(
      new DomainFailure({
        kind: 'unknown',
        status: 400,
        code: 'INVALID_REQUEST',
        message: 'bad edit',
      }),
    );

    expect(classified.kind).toBe('invalidEdit');
    expect(classified.status).toBe(400);
    expect(classified.code).toBe('INVALID_REQUEST');
    expect(classified.message).toBe('bad edit');
  });

  it('Happy path: the classified failure is a new domain failure, not the input', () => {
    const original = new DomainFailure({
      kind: 'unknown',
      status: 404,
      code: 'NOT_FOUND',
      message: 'gone',
    });

    const classified = classifyDomainFailure(original);

    expect(classified).not.toBe(original);
    expect(classified).toBeInstanceOf(DomainFailure);
  });

  it('Happy path: a transport failure becomes the offline kind with no status or code', () => {
    const offline = offlineFailure();

    expect(offline.kind).toBe('offline');
    expect(offline.status).toBeUndefined();
    expect(offline.code).toBeUndefined();
  });
});

describe('failure copy', () => {
  it('Edge: no two kinds resolve to the same copy', () => {
    const copy = (Object.keys(keyByKind) as FailureKind[]).map((kind) => failureMessage(kind));

    expect(new Set(copy).size).toBe(copy.length);
  });

  it('Happy path: each kind resolves to its catalog entry byte-for-byte', () => {
    for (const kind of Object.keys(keyByKind) as FailureKind[]) {
      expect(failureMessage(kind)).toBe(messages[keyByKind[kind]]);
    }
  });

  it('Happy path: the defensive-parse copy resolves from the catalog', () => {
    expect(parseFailureMessage()).toBe(messages['api.error.parse']);
  });
});

describe('session code classification', () => {
  it('Edge: UNAUTHORIZED, FORBIDDEN and RATE_LIMITED map to their dedicated kinds', () => {
    expect(apperrKind('UNAUTHORIZED')).toBe('unauthorized');
    expect(apperrKind('FORBIDDEN')).toBe('forbidden');
    expect(apperrKind('RATE_LIMITED')).toBe('rateLimited');
  });

  it('Edge: the three session kinds resolve their catalog copy byte-for-byte', () => {
    expect(failureMessage('unauthorized')).toBe(messages['api.error.unauthorized']);
    expect(failureMessage('forbidden')).toBe(messages['api.error.forbidden']);
    expect(failureMessage('rateLimited')).toBe(messages['api.error.rateLimited']);
  });

  it('Edge: failureCopy resolves a catalog string and never echoes the server message', () => {
    const failure = classifyDomainFailure(
      new DomainFailure({
        kind: 'unknown',
        status: 500,
        code: 'INTERNAL_ERROR',
        message: 'traceback: secret internal detail',
      }),
    );

    expect(failureCopy(failure)).toBe(messages['api.error.serverError']);
    expect(failureCopy(failure)).not.toContain('traceback');
  });
});

describe('the code-step refusal kinds', () => {
  it('Edge: the invalid-code copy names the newest email and the resend as the next step', () => {
    const copy = messages['api.error.invalidCode'];

    expect(copy).toMatch(/email/i);
    expect(copy).toMatch(/send a new code/i);
    expect(copy).not.toBe(messages['api.error.unknown']);
  });

  it('Edge: the unavailable-send copy names the wait and discloses no account state', () => {
    const copy = messages['api.error.emailUnavailable'];

    expect(copy).toMatch(/try again/i);
    expect(copy).not.toMatch(/account|exist|registered/i);
  });

  it('Edge: no two of the new kinds share copy, and none of them is the generic copy', () => {
    const copy = ['invalidCode', 'emailUnavailable', 'conflict'].map((kind) =>
      failureMessage(kind as FailureKind),
    );

    expect(new Set(copy).size).toBe(copy.length);
    expect(copy).not.toContain(messages['api.error.unknown']);
  });

  it('Edge: a code the table does not classify keeps the generic kind with its raw code and status', () => {
    const classified = classifyDomainFailure(
      new DomainFailure({
        kind: 'unknown',
        status: 418,
        code: 'SOMETHING_NEW',
        message: 'teapot',
      }),
    );

    expect(classified.kind).toBe('unknown');
    expect(classified.code).toBe('SOMETHING_NEW');
    expect(classified.status).toBe(418);
  });

  it('Happy path: each new code resolves its own kind and its own catalog copy', () => {
    expect(apperrKind('OTP_INVALID')).toBe('invalidCode');
    expect(apperrKind('EMAIL_UNAVAILABLE')).toBe('emailUnavailable');
    expect(apperrKind('CONFLICT')).toBe('conflict');

    expect(failureMessage('invalidCode')).toBe(messages['api.error.invalidCode']);
    expect(failureMessage('emailUnavailable')).toBe(messages['api.error.emailUnavailable']);
    expect(failureMessage('conflict')).toBe(messages['api.error.conflict']);
  });

  it('Happy path: the disposable-address refusal resolves its own kind and copy', () => {
    expect(apperrKind('DISPOSABLE_EMAIL')).toBe('disposableEmail');
    expect(failureMessage('disposableEmail')).toBe(messages['api.error.disposableEmail']);
    expect(failureMessage('disposableEmail')).not.toBe(messages['api.error.unknown']);
    expect(failureMessage('disposableEmail')).not.toBe(messages['api.error.conflict']);
  });

  it('Edge: the disposable-address copy names the action without echoing the address', () => {
    const copy = failureMessage('disposableEmail');

    expect(copy).toMatch(/permanent email/i);
    expect(copy).not.toMatch(/@/);
  });

  it('Happy path: the copy comes from the catalog, never from the server message', () => {
    const failure = classifyDomainFailure(
      new DomainFailure({
        kind: 'unknown',
        status: 401,
        code: 'OTP_INVALID',
        message: 'internal detail about the stored code',
      }),
    );

    expect(failureCopy(failure)).toBe(messages['api.error.invalidCode']);
    expect(failureCopy(failure)).not.toContain('internal detail');
  });

  it('Happy path: failureKind resolves the kind a surface branches on', () => {
    const failure = classifyDomainFailure(
      new DomainFailure({ kind: 'unknown', status: 409, code: 'CONFLICT' }),
    );

    expect(failureKind(failure)).toBe('conflict');
    expect(failureKind(new Error('not a failure'))).toBe('unknown');
  });
});
