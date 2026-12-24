export const commonMessages = {
  'common.retry': 'Try again',
  'common.save': 'Save',
  'common.cancel': 'Cancel',
  'common.close': 'Close',
  'common.back': 'Back',
  'common.notNow': 'Not now',
  'common.loading': 'Loading…',
  'common.signingOut': 'Signing out…',
  'common.seePlans': 'Compare plans',
  'common.signOutFailed': 'Sign-out failed. Try again.',
  'kind.npc': 'NPC',
  'kind.enemy': 'Enemy',
  'notFound.title': 'Page not found',
  'notFound.body': 'The address you opened does not match a screen.',
  'notFound.action': 'Return to the workspace',
  'api.error.clientFault':
    'The app sent a request the server could not read. Reload and try again.',
  'api.error.invalidEdit': 'That value is not allowed and was not saved. Change it and try again.',
  'api.error.renderMismatch': 'This sheet no longer matches its template. Reload to continue.',
  'api.error.notFound': 'That sheet no longer exists. It may have been deleted.',
  'api.error.serverError': 'The server had a problem. Try again in a moment.',
  'api.error.offline': 'No connection to the server. Check your connection and try again.',
  'api.error.unknown': 'Something went wrong. Try again.',
  'api.error.parse': "The app could not read the server's answer. Try again in a moment.",
  'api.error.unauthorized': 'Your session has ended. Sign in again.',
  'api.error.forbidden': 'That action was refused. Reload the app and try again.',
  'api.error.rateLimited': 'Too many attempts. Wait a moment and try again.',
  'api.error.connectionLimit': 'Too many live chat connections. Close one and try again.',
  'api.error.invalidCode':
    'That code is not valid or has expired. Check the newest email, or send a new code.',
  'api.error.emailUnavailable': 'We could not send the code right now. Try again in a moment.',
  'api.error.conflict': 'That email already has an account. Sign in instead.',
  'api.error.disposableEmail':
    'Use a permanent email address. Disposable addresses cannot receive your code.',
  'api.error.sheetLimitReached':
    'Your plan has no room for another sheet of this kind. Remove one to make space.',
  'api.error.generationInProgress': 'You already have a sheet being generated. Finish it first.',
  'api.error.planUpgradeRequired':
    'AI generation is part of Pro. Your Free plan keeps the sheets you already have.',
  'api.error.quotaExceeded': "You have used today's generations. Try again after the reset.",
  'api.error.llmConsentRequired': 'Confirm the AI disclosure to generate a sheet.',
  'api.error.providerUnavailable':
    'Generation is unavailable right now. Your generation was refunded. Try again later.',
  'api.error.generationCapReached': 'Generation is busy today. Try again tomorrow.',
  'api.error.generationFailed': "We couldn't generate it. Your generation was refunded. Try again.",
  'api.error.generationTimeout':
    'This is taking longer than usual. You can keep waiting or come back later.',
  'api.error.alreadySubscribed': 'You already have the paid plan.',
  'api.error.billingUnavailable': 'Billing is unavailable right now. Try again in a moment.',
  'api.error.noSubscription': 'You have no subscription to manage yet.',
  'api.error.invalidInvite':
    'That invite is not valid. Ask your game master for a current link, and check the password.',
  'api.error.passwordRequired': 'This campaign is protected by a password. Enter it to join.',
  'api.error.campaignFull': 'This campaign has no free player seats.',
  'api.error.refundNotEligible':
    'This refund is no longer available. A refund covers your first payment, within 7 days, once per account.',
  'api.error.stepUpRequired': 'Confirm it is you to continue.',
  'api.error.stepUpInvalid': 'That confirmation belongs to another action. Confirm again.',
  'api.error.passwordTooLong':
    'That password is longer than the 72-byte limit. Shorten it and try again.',
  'api.error.sheetImportSchemaUnsupported': 'This file uses a sheet format this app cannot read.',
  'api.error.campaignNotFound': 'That campaign is no longer available. It may have been deleted.',
  'api.error.campaignForbidden': 'Your role in this campaign does not allow that action.',
  'api.error.templateMismatch':
    'That character uses a different template from this campaign. Pick a character of the same template.',
  'api.error.sheetAlreadyLinked':
    'That character is already linked to a campaign. Unlink it there first.',
  'api.error.sheetKindMismatch':
    'Only NPC and enemy sheets can be linked this way. A character sheet keeps its own campaign.',
  'api.error.planLimitReached':
    'Your plan has no room for another campaign. Delete one to make space.',
  'app.name': 'Legnaris',
  'nav.primaryLabel': 'Primary',
  'nav.sheets': 'Sheets',
  'nav.logout': 'Sign out',
  'nav.sectionWorkspace': 'Workspace',
  'nav.tagline': 'Character sheets',
  'nav.account': 'Account',
  'nav.menu': 'Menu',
  'nav.markMenu': 'Workspace menu',

  'nav.plans': 'Plans',
  'nav.campaigns': 'Campaigns',
  'nav.sheetLevel': 'Sheet',
  'nav.campaignLevel': 'Campaign',
  'nav.generateLevel': 'Generate character',

  'ads.label': 'Advertisement',

  'ui.dismiss': 'Dismiss',
} as const;
