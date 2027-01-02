import { useEffect, useId, useLayoutEffect, useRef, useState, useSyncExternalStore } from 'react';
import { Fragment } from 'react';
import type { FormEvent, KeyboardEvent, RefObject } from 'react';
import { createPortal } from 'react-dom';
import { useCampaignChat } from '../realtime/use_campaign_chat';
import type { CampaignChatHandle } from '../realtime/use_campaign_chat';
import type { ChatError } from '../realtime/campaign_chat';
import type { ChatCollapsedStore } from './chat_collapsed_store';
import { createBrowserChatCollapsedStore } from './chat_collapsed_store';
import type { ChatReadStore } from './chat_read_store';
import type { ChatMessage } from '../api/models/chat';
import { CHAT_MAX_TEXT_LENGTH } from '../realtime/campaign_chat';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { ArrowDownIcon, ChatIcon, ChevronRightIcon, TrashIcon } from '../ui/icons';
import { useCompactChat } from './use_compact_chat';
import { useTouchPointer } from './use_touch_pointer';
import { useChatUnread } from './use_chat_unread';
import { usePageVisible } from './use_page_visible';
import './chat.css';

function timeText(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return '';
  }
  return new Intl.DateTimeFormat('en', { hour: 'numeric', minute: '2-digit' }).format(date);
}

function localDay(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

function chatDayKey(iso: string): string | null {
  const date = new Date(iso);
  return Number.isNaN(date.getTime())
    ? null
    : `${date.getFullYear()}-${date.getMonth()}-${date.getDate()}`;
}

export function chatDayLabel(iso: string, now: Date = new Date()): string | null {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return null;
  }
  const reference = Number.isNaN(now.getTime()) ? new Date() : now;
  const today = localDay(reference);
  const yesterday = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 1);
  const day = localDay(date);
  if (day.getTime() === today.getTime()) {
    return message('chat.dayToday');
  }
  if (day.getTime() === yesterday.getTime()) {
    return message('chat.dayYesterday');
  }
  return new Intl.DateTimeFormat('en', { day: 'numeric', month: 'short', year: 'numeric' }).format(
    date,
  );
}

function authorName(source: ChatMessage): string {
  return source.author.deleted ? message('chat.exMember') : source.author.username;
}

function errorCopy(error: ChatError, waitSeconds: number): string | undefined {
  switch (error.code) {
    case 'RATE_LIMITED':
      return waitSeconds > 0 ? message('chat.rateLimitedNotice') : undefined;
    case 'MESSAGE_TOO_LONG':
      return messageWith('chat.tooLong', { count: CHAT_MAX_TEXT_LENGTH });
    case 'MESSAGE_EMPTY':
      return message('chat.emptyText');
    case 'NOT_CONNECTED':
      return message('chat.notConnected');
    case 'FORBIDDEN':
      return message('chat.forbidden');
    case 'MESSAGE_NOT_FOUND':
      return message('chat.messageNotFound');
    case 'CAMPAIGN_NOT_FOUND':
    case 'NOT_SUBSCRIBED':
      return message('chat.campaignNotFound');
    case 'HISTORY_FAILED':
      return message('chat.historyFailed');
    default:
      return message('chat.genericError');
  }
}

function continuesOwnGroup(
  previous: ChatMessage | undefined,
  member: CampaignChatHandle['member'],
  createdAt: string,
): boolean {
  return (
    previous !== undefined &&
    member !== null &&
    !startsMessageGroup(previous, {
      ...previous,
      author: { ...previous.author, userId: member.userId, deleted: false },
      createdAt:
        Date.parse(createdAt) < Date.parse(previous.createdAt) ? previous.createdAt : createdAt,
    })
  );
}

export const CHAT_GROUP_WINDOW_MS = 5 * 60 * 1000;

export function startsMessageGroup(
  previous: ChatMessage | undefined,
  current: ChatMessage,
): boolean {
  if (previous === undefined) {
    return true;
  }
  if (previous.author.userId !== current.author.userId) {
    return true;
  }
  if (previous.deleted || current.deleted) {
    return true;
  }
  if (previous.author.deleted || current.author.deleted) {
    return true;
  }
  const before = Date.parse(previous.createdAt);
  const after = Date.parse(current.createdAt);
  if (!Number.isFinite(before) || !Number.isFinite(after)) {
    return true;
  }
  if (chatDayKey(previous.createdAt) !== chatDayKey(current.createdAt)) {
    return true;
  }
  return after < before || after - before > CHAT_GROUP_WINDOW_MS;
}

function canDelete(source: ChatMessage, chat: CampaignChatHandle): boolean {
  if (source.deleted || chat.member === null) {
    return false;
  }
  return chat.member.role === 'gm' || chat.member.userId === source.author.userId;
}

function MessageRow({
  source,
  chat,
  grouped,
  onDelete,
}: {
  readonly source: ChatMessage;
  readonly chat: CampaignChatHandle;
  readonly grouped: boolean;
  readonly onDelete: (source: ChatMessage) => void;
}) {
  const name = authorName(source);
  const deleteLabel = messageWith('chat.deleteLabel', { name });
  const gm = source.author.role === 'gm' && !source.author.deleted;
  const deletable = canDelete(source, chat);
  const deleteButton = deletable ? (
    <Button
      variant="ghost"
      size="sm"
      className={grouped ? 'lg-chat__delete lg-chat__delete--floating' : 'lg-chat__delete'}
      label={deleteLabel}
      icon={<TrashIcon />}
      onClick={() => onDelete(source)}
    >
      <span className="lg-chat__visually-hidden">{deleteLabel}</span>
    </Button>
  ) : null;
  return (
    <li
      className={`lg-chat__message${grouped ? ' lg-chat__message--grouped' : ''}`}
      data-message-id={source.id}
    >
      {grouped ? (
        <div className="lg-chat__visually-hidden">
          <span>{name}</span>
          {gm ? <span>{message('chat.gmBadge')}</span> : null}
          <time dateTime={source.createdAt}>{timeText(source.createdAt)}</time>
        </div>
      ) : (
        <div className="lg-chat__meta">
          <span className="lg-chat__author">{name}</span>
          {gm ? <span className="lg-chat__badge">{message('chat.gmBadge')}</span> : null}
          <time className="lg-chat__time" dateTime={source.createdAt}>
            {timeText(source.createdAt)}
          </time>
          {deleteButton}
        </div>
      )}
      {grouped ? deleteButton : null}
      {source.deleted ? (
        <p className="lg-chat__text lg-chat__text--removed">{message('chat.removed')}</p>
      ) : (
        <p className="lg-chat__text">{source.text}</p>
      )}
    </li>
  );
}

function RateLimitedNotice({ chat }: { readonly chat: CampaignChatHandle }) {
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, []);

  const error = chat.error;
  const until =
    error?.code === 'RATE_LIMITED' && error.retryAfterSeconds !== undefined
      ? error.receivedAt + error.retryAfterSeconds * 1000
      : 0;
  const rawWait = until > now ? Math.max(1, Math.ceil((until - now) / 1000)) : 0;
  const wait =
    error?.retryAfterSeconds === undefined ? rawWait : Math.min(rawWait, error.retryAfterSeconds);

  return (
    <p className="lg-chat__notice" aria-live="polite">
      {message('chat.ticketRateLimitedNotice')}
      {wait > 0 ? (
        <span aria-hidden="true">
          {' '}
          {messageWith('chat.rateLimitedCountdown', { seconds: wait })}
        </span>
      ) : null}{' '}
      <Button
        variant="ghost"
        size="sm"
        label={message('chat.retry')}
        disabled={wait > 0}
        onClick={chat.retry}
      />
    </p>
  );
}

function ConnectionNotice({ chat }: { readonly chat: CampaignChatHandle }) {
  if (chat.connection === 'rate-limited') {
    return <RateLimitedNotice chat={chat} />;
  }
  if (chat.connection === 'connection-limit') {
    return (
      <p className="lg-chat__notice" aria-live="polite">
        {message('chat.connectionLimit')}{' '}
        <Button variant="ghost" size="sm" label={message('chat.retry')} onClick={chat.retry} />
      </p>
    );
  }
  if (chat.connection === 'session-expired') {
    return (
      <p className="lg-chat__notice" aria-live="polite">
        {message('chat.sessionExpired')}
      </p>
    );
  }
  if (chat.connection === 'offline') {
    return (
      <p className="lg-chat__notice" aria-live="polite">
        {message('chat.offline')}{' '}
        <Button variant="ghost" size="sm" label={message('chat.retry')} onClick={chat.retry} />
      </p>
    );
  }
  if (chat.connection === 'reconnecting') {
    return (
      <p className="lg-chat__notice" aria-live="polite">
        {message('chat.reconnecting')}
      </p>
    );
  }
  if (chat.connection === 'connecting' && chat.member === null) {
    return (
      <p className="lg-chat__notice" aria-live="polite">
        {message('chat.connecting')}
      </p>
    );
  }
  return null;
}

interface ChatDraft {
  readonly text: string;
  readonly edit: (text: string) => void;
  readonly sent: (clientId: string, text: string) => void;
}

function useChatDraft(error: ChatError | null): ChatDraft {
  const [text, setText] = useState('');
  const [lastSent, setLastSent] = useState<{ clientId: string; text: string } | null>(null);

  if (lastSent !== null && error?.clientId === lastSent.clientId) {
    setText(text === '' ? lastSent.text : text);
    setLastSent(null);
  }

  return {
    text,
    edit: setText,
    sent: (clientId, sentText) => {
      setLastSent({ clientId, text: sentText });
      setText('');
    },
  };
}

function ChatConversation({
  chat,
  draft,
  active,
}: {
  readonly chat: CampaignChatHandle;
  readonly draft: ChatDraft;
  readonly active: boolean;
}) {
  const touch = useTouchPointer();
  const [pendingDelete, setPendingDelete] = useState<ChatMessage | null>(null);
  const [now, setNow] = useState(() => Date.now());
  const composerError = chat.connection === 'rate-limited' ? null : chat.error;
  const retryUntil =
    composerError?.code === 'RATE_LIMITED' && composerError.retryAfterSeconds !== undefined
      ? composerError.receivedAt + composerError.retryAfterSeconds * 1000
      : 0;
  const listRef = useRef<HTMLOListElement>(null);
  const formRef = useRef<HTMLFormElement>(null);
  const composerRef = useRef<HTMLTextAreaElement>(null);
  const stickToBottom = useRef(true);
  const messageLabelId = useId();
  const [announcement, setAnnouncement] = useState('');
  const announcedId = useRef<string | undefined>(undefined);
  const [newIds, setNewIds] = useState<readonly string[]>([]);
  const knownMessages = useRef<Map<string, ChatMessage> | null>(null);
  const [day, setDay] = useState(() => localDay(new Date()));

  const rawWait = retryUntil > now ? Math.max(1, Math.ceil((retryUntil - now) / 1000)) : 0;
  const waitSeconds =
    composerError?.retryAfterSeconds === undefined
      ? rawWait
      : Math.min(rawWait, composerError.retryAfterSeconds);
  const text = draft.text;
  const overLimit = [...text].length > CHAT_MAX_TEXT_LENGTH;

  useEffect(() => {
    if (retryUntil <= Date.now()) {
      return undefined;
    }
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [retryUntil]);

  useEffect(() => {
    const refresh = () => setDay(localDay(new Date()));
    const next = new Date(day.getFullYear(), day.getMonth(), day.getDate() + 1);
    const delay = Math.max(1000, next.getTime() - Date.now());
    const timer = window.setTimeout(refresh, delay);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [day]);

  useEffect(() => {
    const latest = chat.messages[chat.messages.length - 1];
    if (latest === undefined) {
      return;
    }
    if (!active) {
      announcedId.current = latest.id;
      return;
    }
    if (announcedId.current === undefined) {
      announcedId.current = latest.id;
      return;
    }
    if (announcedId.current === latest.id) {
      return;
    }
    const previous = announcedId.current;
    announcedId.current = latest.id;
    const index = chat.messages.findIndex((source) => source.id === previous);
    const fresh = index === -1 ? [] : chat.messages.slice(index + 1);
    const last = fresh[fresh.length - 1];
    if (last === undefined || last.author.userId === chat.member?.userId || last.deleted) {
      setAnnouncement('');
      return;
    }
    setAnnouncement(
      messageWith(last.author.role === 'gm' ? 'chat.announceGm' : 'chat.announce', {
        name: last.author.deleted ? message('chat.exMember') : last.author.username,
        text: last.text,
      }),
    );
  }, [active, chat.member, chat.messages]);

  useEffect(() => {
    const previous = knownMessages.current;
    knownMessages.current = new Map(chat.messages.map((source) => [source.id, source]));
    if (previous === null) {
      return;
    }
    const oldest = previous.values().next().value;
    const fresh = chat.messages.filter((source) => !previous.has(source.id));
    const olderOnly =
      oldest !== undefined &&
      fresh.every(
        (source) =>
          source.createdAt < oldest.createdAt ||
          (source.createdAt === oldest.createdAt && source.id < oldest.id),
      );
    if (stickToBottom.current || olderOnly) {
      return;
    }
    const added = fresh
      .filter((source) => source.author.userId !== chat.member?.userId && !source.deleted)
      .map((source) => source.id);
    if (added.length > 0) {
      setNewIds((current) => [...current, ...added.filter((id) => !current.includes(id))]);
    }
  }, [chat.member?.userId, chat.messages]);

  const newCount = newIds.filter((id) =>
    chat.messages.some((source) => source.id === id && !source.deleted),
  ).length;

  const lastMessage = chat.messages[chat.messages.length - 1];
  const totalMessages = chat.messages.length + chat.pending.length;
  const lastReadable = chat.messages.findLast((m) => chatDayKey(m.createdAt) !== null);
  const lastDay = chatDayKey(lastReadable?.createdAt ?? '');

  useLayoutEffect(() => {
    const list = listRef.current;
    if (list !== null && stickToBottom.current) {
      list.scrollTop = list.scrollHeight;
    }
  }, [totalMessages, chat.loadingHistory, chat.pending]);

  const send = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (text.trim() === '' || waitSeconds > 0) {
      return;
    }
    const clientId = chat.send(text);
    if (clientId !== null) {
      draft.sent(clientId, text);
      stickToBottom.current = true;
      setNewIds([]);
    }
  };

  const onComposerKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (!touch && event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
      event.preventDefault();
      formRef.current?.requestSubmit();
    }
  };

  const onScroll = () => {
    const list = listRef.current;
    if (list === null) {
      return;
    }
    const atBottom = list.scrollHeight - list.scrollTop - list.clientHeight < 32;
    stickToBottom.current = atBottom;
    if (atBottom) {
      setNewIds([]);
    }
    if (list.scrollTop <= 0 && chat.hasMore && !chat.loadingOlder) {
      stickToBottom.current = false;
      void chat.loadOlder();
    }
  };

  const jumpToLatest = () => {
    const list = listRef.current;
    stickToBottom.current = true;
    setNewIds([]);
    if (list !== null) {
      list.scrollTop = list.scrollHeight;
      list.focus({ preventScroll: true });
    }
  };

  const visibleError = composerError === null ? undefined : errorCopy(composerError, waitSeconds);
  const canWrite = chat.member !== null && chat.connection === 'ready' && !chat.loadingHistory;

  return (
    <div className="lg-chat__body">
      <ConnectionNotice chat={chat} />
      <p className="lg-chat__visually-hidden" aria-live="polite" aria-atomic="true">
        {announcement}
      </p>
      <div className="lg-chat__thread">
        <ol
          ref={listRef}
          className="lg-chat__messages"
          aria-label={message('chat.messagesLabel')}
          aria-busy={chat.loadingHistory || chat.loadingOlder}
          tabIndex={0}
          onScroll={onScroll}
        >
          {chat.hasMore ? (
            <li className="lg-chat__older">
              <Button
                variant="ghost"
                size="sm"
                label={
                  chat.loadingOlder ? message('chat.loadingEarlier') : message('chat.loadEarlier')
                }
                loading={chat.loadingOlder}
                onClick={() => void chat.loadOlder()}
              />
            </li>
          ) : null}
          {chat.loadingHistory && chat.messages.length === 0 ? (
            <li className="lg-chat__empty">{message('chat.loading')}</li>
          ) : null}
          {!chat.loadingHistory &&
          totalMessages === 0 &&
          chat.member !== null &&
          chat.error?.code !== 'HISTORY_FAILED' ? (
            <li className="lg-chat__empty">{message('chat.empty')}</li>
          ) : null}
          {chat.messages.map((source, index) => {
            const previous = chat.messages[index - 1];
            const dayLabel = chatDayLabel(source.createdAt, day);
            const lastReadable = chat.messages
              .slice(0, index)
              .reverse()
              .find((candidate) => chatDayKey(candidate.createdAt) !== null);
            const dayChanged =
              dayLabel !== null &&
              chatDayKey(source.createdAt) !== chatDayKey(lastReadable?.createdAt ?? '');
            return (
              <Fragment key={source.id}>
                {dayChanged ? (
                  <li className="lg-chat__day">
                    <span>{dayLabel}</span>
                  </li>
                ) : null}
                <MessageRow
                  source={source}
                  chat={chat}
                  grouped={!startsMessageGroup(previous, source)}
                  onDelete={setPendingDelete}
                />
              </Fragment>
            );
          })}
          {chat.pending.flatMap((pending, index) => {
            const previous = chat.pending[index - 1];
            const previousDay = index === 0 ? lastDay : chatDayKey(previous?.createdAt ?? '');
            const dayChanged = chatDayKey(pending.createdAt) !== previousDay;
            const gap = Date.parse(pending.createdAt) - Date.parse(previous?.createdAt ?? '');
            const grouped =
              index === 0
                ? continuesOwnGroup(lastMessage, chat.member, pending.createdAt)
                : !dayChanged && gap >= 0 && gap <= CHAT_GROUP_WINDOW_MS;
            const label = dayChanged ? chatDayLabel(pending.createdAt, day) : null;
            const dayRow = label ? (
              <li className="lg-chat__day" key={index}>
                {label}
              </li>
            ) : null;
            return [
              ...(dayRow ? [dayRow] : []),
              <li
                className={`lg-chat__message lg-chat__message--pending${grouped ? ' lg-chat__message--grouped' : ''}`}
                key={pending.clientId}
              >
                {grouped ? (
                  <div className="lg-chat__visually-hidden">
                    <span>{message('chat.you')}</span>
                  </div>
                ) : (
                  <div className="lg-chat__meta">
                    <span className="lg-chat__author">{message('chat.you')}</span>
                  </div>
                )}
                <p className="lg-chat__text">{pending.text}</p>
              </li>,
            ];
          })}
        </ol>
        {newCount > 0 ? (
          <Button
            variant="primary"
            size="sm"
            className="lg-chat__new-pill"
            icon={<ArrowDownIcon />}
            label={
              newCount === 1
                ? message('chat.newMessageOne')
                : messageWith('chat.newMessages', { count: newCount })
            }
            onClick={jumpToLatest}
          />
        ) : null}
      </div>
      {visibleError === undefined ? null : (
        <p className="lg-chat__error" role="alert">
          {visibleError}{' '}
          {chat.error?.code === 'RATE_LIMITED' && waitSeconds > 0 ? (
            <span aria-hidden="true">
              {messageWith('chat.rateLimitedCountdown', { seconds: waitSeconds })}
            </span>
          ) : null}
          {chat.error?.code === 'HISTORY_FAILED' ? (
            <Button
              variant="ghost"
              size="sm"
              label={message('chat.retry')}
              onClick={() => void chat.loadHistory()}
            />
          ) : null}
        </p>
      )}
      <form ref={formRef} className="lg-chat__composer" onSubmit={send}>
        <label className="lg-chat__visually-hidden" htmlFor={messageLabelId}>
          {message('chat.messageLabel')}
        </label>
        <textarea
          ref={composerRef}
          id={messageLabelId}
          className="lg-chat__input"
          rows={2}
          value={text}
          placeholder={message('chat.placeholder')}
          aria-describedby={`${messageLabelId}-hint`}
          disabled={!canWrite}
          onChange={(event) => draft.edit(event.target.value)}
          onKeyDown={onComposerKeyDown}
        />
        <span className="lg-chat__visually-hidden" id={`${messageLabelId}-hint`}>
          {messageWith('chat.lengthHint', { count: CHAT_MAX_TEXT_LENGTH })}
        </span>
        <div className="lg-chat__composer-actions">
          <span
            className={`lg-chat__count${overLimit ? ' lg-chat__count--over' : ''}`}
            aria-hidden="true"
          >
            {[...text].length}/{CHAT_MAX_TEXT_LENGTH}
          </span>
          <Button
            type="submit"
            size="sm"
            label={message('chat.send')}
            disabled={!canWrite || waitSeconds > 0 || text.trim() === '' || overLimit}
          />
        </div>
      </form>
      <Dialog
        open={pendingDelete !== null}
        title={message('chat.deleteTitle')}
        description={message('chat.deleteBody')}
        closeLabel={message('common.close')}
        onClose={() => setPendingDelete(null)}
        tone="danger"
        actions={
          <>
            <Button
              variant="outline"
              label={message('chat.keep')}
              onClick={() => setPendingDelete(null)}
            />
            <Button
              variant="danger"
              label={message('chat.deleteConfirm')}
              onClick={() => {
                if (pendingDelete !== null) {
                  chat.deleteMessage(pendingDelete.id);
                }
                setPendingDelete(null);
                window.requestAnimationFrame(() => {
                  const target = composerRef.current?.disabled
                    ? listRef.current
                    : composerRef.current;
                  target?.focus();
                });
              }}
            />
          </>
        }
      />
    </div>
  );
}

const CHAT_SLOT_SELECTOR = '[data-sheet-chat]';

function chatSlotSnapshot(): HTMLElement | null {
  return document.querySelector<HTMLElement>(CHAT_SLOT_SELECTOR);
}

function subscribeChatSlot(onChange: () => void): () => void {
  if (typeof MutationObserver === 'undefined') {
    return () => undefined;
  }
  const observer = new MutationObserver(onChange);
  observer.observe(document.body, { childList: true, subtree: true });
  return () => observer.disconnect();
}

function noopSubscribe(): () => void {
  return () => undefined;
}

function useChatLauncherSlot(enabled: boolean): HTMLElement | null {
  const slot = useSyncExternalStore(
    enabled ? subscribeChatSlot : noopSubscribe,
    chatSlotSnapshot,
    () => null,
  );
  return enabled ? slot : null;
}

export function unreadBadgeLabel(count: number, capped: boolean): string | null {
  if (count <= 0) {
    return null;
  }
  return count > 99 ? '99+' : capped ? `${count}+` : `${count}`;
}

function UnreadBadge({ count, capped }: { readonly count: number; readonly capped: boolean }) {
  const label = unreadBadgeLabel(count, capped);
  if (label === null) {
    return null;
  }
  return (
    <span className="lg-chat__unread" aria-hidden="true">
      {label}
    </span>
  );
}

function openChatLabel(unread: number, capped: boolean): string {
  if (unread === 1 && !capped) {
    return message('chat.openUnreadOne');
  }
  if (unread > 1 || capped) {
    return messageWith('chat.openUnread', { count: capped ? `${unread}+` : unread });
  }
  return message('chat.open');
}

function DesktopPanel({
  open,
  onOpen,
  onCollapse,
  chat,
  draft,
  unread,
  capped,
  railRef,
  headingRef,
}: {
  readonly open: boolean;
  readonly onOpen: () => void;
  readonly onCollapse: () => void;
  readonly chat: CampaignChatHandle;
  readonly draft: ChatDraft;
  readonly unread: number;
  readonly capped: boolean;
  readonly railRef: RefObject<HTMLButtonElement | null>;
  readonly headingRef: RefObject<HTMLHeadingElement | null>;
}) {
  const headingId = useId();

  if (!open) {
    return (
      <aside className="lg-chat lg-chat--collapsed" aria-label={message('chat.title')}>
        <button
          ref={railRef}
          type="button"
          className="lg-chat__rail"
          aria-label={openChatLabel(unread, capped)}
          aria-expanded={false}
          onClick={onOpen}
        >
          <ChatIcon size="20" />
          <span className="lg-chat__rail-label">{message('chat.title')}</span>
          <UnreadBadge count={unread} capped={capped} />
        </button>
      </aside>
    );
  }

  return (
    <aside className="lg-chat" aria-labelledby={headingId}>
      <header className="lg-chat__header">
        <h2 ref={headingRef} className="lg-chat__title" id={headingId} tabIndex={-1}>
          {message('chat.title')}
        </h2>
        <Button
          variant="ghost"
          size="sm"
          className="lg-chat__icon-button"
          label={message('chat.collapse')}
          icon={<ChevronRightIcon />}
          onClick={onCollapse}
        >
          <span className="lg-chat__visually-hidden">{message('chat.collapse')}</span>
        </Button>
      </header>
      <ChatConversation chat={chat} draft={draft} active />
    </aside>
  );
}

export function CampaignChat({
  campaignId,
  readStore,
  collapsedStore: providedCollapsedStore,
}: {
  readonly campaignId: string;
  readonly readStore?: ChatReadStore;
  readonly collapsedStore?: ChatCollapsedStore;
}) {
  const chat = useCampaignChat(campaignId);
  const draft = useChatDraft(chat.error);
  const compact = useCompactChat();
  const visible = usePageVisible();
  const collapsedStore = providedCollapsedStore ?? createBrowserChatCollapsedStore();
  const [open, setOpen] = useState(() => !collapsedStore.read(campaignId));
  const [sheetOpen, setSheetOpen] = useState(false);
  const railRef = useRef<HTMLButtonElement>(null);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const previousOpen = useRef<boolean | null>(null);
  const { unread, capped } = useChatUnread(
    campaignId,
    chat,
    (compact ? sheetOpen : open) && visible,
    !compact && !open,
    readStore,
  );

  useEffect(() => {
    if (compact) {
      previousOpen.current = null;
      return;
    }
    const wasOpen = previousOpen.current;
    previousOpen.current = open;
    if (wasOpen === null || wasOpen === open) {
      return;
    }
    if (open) {
      headingRef.current?.focus();
    } else {
      railRef.current?.focus();
    }
  }, [compact, open]);

  const setDesktopOpen = (next: boolean) => {
    collapsedStore.setCollapsed(campaignId, !next);
    setOpen(next);
  };

  useEffect(() => {
    const body = document.body;
    body.classList.remove('lg-chat-open', 'lg-chat-collapsed');
    if (!compact && !chat.ended) {
      body.classList.add('lg-chat-open');
      if (!open) {
        body.classList.add('lg-chat-collapsed');
      }
    }
    return () => body.classList.remove('lg-chat-open', 'lg-chat-collapsed');
  }, [compact, open, chat.ended]);

  const cardSlot = useChatLauncherSlot(compact && !chat.ended);

  if (chat.ended) {
    return null;
  }

  if (compact) {
    const launcher = (
      <button
        type="button"
        className="lg-chat-launcher"
        aria-label={openChatLabel(unread, capped)}
        aria-haspopup="dialog"
        aria-expanded={sheetOpen}
        onClick={() => setSheetOpen(true)}
      >
        <ChatIcon size="20" />
        <UnreadBadge count={unread} capped={capped} />
      </button>
    );
    return (
      <>
        {cardSlot === null ? (
          <button
            type="button"
            className="lg-chat-fab"
            aria-label={openChatLabel(unread, capped)}
            aria-haspopup="dialog"
            aria-expanded={sheetOpen}
            onClick={() => setSheetOpen(true)}
          >
            <ChatIcon size="20" />
            <UnreadBadge count={unread} capped={capped} />
          </button>
        ) : (
          createPortal(launcher, cardSlot)
        )}
        <Dialog
          open={sheetOpen}
          title={message('chat.title')}
          closeLabel={message('common.close')}
          onClose={() => setSheetOpen(false)}
          className="lg-chat-sheet"
          placement="bottom"
        >
          <ChatConversation chat={chat} draft={draft} active />
        </Dialog>
      </>
    );
  }

  return (
    <DesktopPanel
      open={open}
      onOpen={() => setDesktopOpen(true)}
      onCollapse={() => setDesktopOpen(false)}
      chat={chat}
      draft={draft}
      unread={unread}
      capped={capped}
      railRef={railRef}
      headingRef={headingRef}
    />
  );
}
